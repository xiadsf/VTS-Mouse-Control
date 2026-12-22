// Package vts 是 VTube Studio 公共 API（VTubeStudioPublicAPI）的 WebSocket 客户端。
//
// 逐行移植自 main.py 第 2001-2226 行的 class VTSClient。原实现基于 pyvts
// （.venv/Lib/site-packages/pyvts/vts.py 与 pyvts/vts_request.py），这里不引入
// pyvts，改用 github.com/coder/websocket 手写等价的报文与认证流程：
//
//   - 报文五字段与 pyvts.VTSRequest.BaseRequest 完全一致：
//     apiName / apiVersion / requestID / messageType / data（data 允许为 null）。
//   - 认证流程与 pyvts.vts.request_authenticate_token + request_authenticate 一致：
//     先读缓存 token；没有就发 AuthenticationTokenRequest（VTS 弹窗里点「允许」），
//     拿到后写回 tokenPath；再用 AuthenticationRequest 换 data.authenticated=true。
//   - 读回包的归属与 Python 不同但语义等价（见 Request 与 readLoop 的注释）：
//     Python 用后台 drain 协程 + 请求前 _pause_receiver() 独占 recv；Go 用常驻读
//     协程 + requestID 挂起表，注入回包无人认领就直接丢弃。
//
// 生命周期与 Python 一致：一个 Client 对应一次连接（Python engine_loop 每轮都新建
// VTSClient），Close 之后不可复用。
package vts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"vtsmc/internal/config"
)

// ErrNotConnected 表示还没有连上 VTS，或者连接已经断开。
// Python 在同类情况下会抛 AttributeError / ConnectionClosed；Go 用哨兵错误，
// 方便调用方用 errors.Is 判断。
var ErrNotConnected = errors.New("vts: 未连接（WebSocket 尚未建立或已断开）")

// ErrClosed 表示 Client 已经 Close（一个 Client 只对应一次连接，不能复用）。
var ErrClosed = errors.New("vts: 连接已关闭（Client 已 Close）")

// response 是读协程交给等待方的一条结果：要么是匹配的回包，要么是连接终止原因。
type response struct {
	msg map[string]any
	err error
}

// Client 是一次 VTS 连接（对应 Python 的 class VTSClient 实例）。
type Client struct {
	url       string // ws://host:port（Python __init__ 里的 self.url）
	tokenPath string // 认证 token 缓存文件（Python TOKEN_PATH）
	logf      func(string)

	mu      sync.Mutex
	conn    *websocket.Conn
	closed  bool
	pending map[string]chan response // requestID -> 正在等这条回包的请求
	connErr error                    // 读协程的终止原因

	readerDone chan struct{}

	reqSeq atomic.Uint64 // request() 唯一 requestID 的序号（Python _req_seq）
	sent   atomic.Int64  // 对应 Python _send_counter（只统计注入发送）
	recv   atomic.Int64  // 对应 Python _recv_counter（收到的每条回包）

	modelMu     sync.Mutex
	modelName   string
	modelID     string
	modelParams int

	hkMu        sync.Mutex
	hotkeyCache map[string]string // 热键名 / ID -> hotkeyID（Python _hotkey_cache）

	// 60fps 注入热路径复用的缓冲：只被 InjectParams 使用，避免每帧重建
	// parameterValues 切片与序列化缓冲（Python 每帧现建 dict，Go 侧可以安全复用）。
	injectMu     sync.Mutex
	injectParams []injectParameter
	injectBuf    bytes.Buffer
	injectEnc    *json.Encoder
}

// NewClient 对应 Python VTSClient.__init__：只记下 host/port、token 缓存路径和日志
// 回调，不做任何 IO。连接串与 Python 完全一致（ws://host:port，本地 API 不用 wss）。
func NewClient(cfg config.Config, tokenPath string, logf func(string)) *Client {
	if logf == nil {
		logf = func(string) {}
	}
	c := &Client{
		url:         fmt.Sprintf("ws://%s:%d", cfg.Connection.Host, cfg.Connection.Port),
		tokenPath:   tokenPath,
		logf:        logf,
		pending:     make(map[string]chan response),
		readerDone:  make(chan struct{}),
		hotkeyCache: make(map[string]string),
	}
	// 注入报文的编码器绑定在 Client 自己的缓冲上，60fps 下只做 Reset，不重新分配。
	// SetEscapeHTML(false) 让输出更接近 Python json.dumps（不转义 < > &）。
	c.injectEnc = json.NewEncoder(&c.injectBuf)
	c.injectEnc.SetEscapeHTML(false)
	return c
}

// Connect 对应 Python 的 connect_and_auth()：
// 连接 WebSocket → 读/申请 token → 认证 → 读取当前模型信息。
//
// Python 用 bool 返回值表示失败（具体原因已经写进日志）；Go 额外返回 error，
// 让主引擎可以拼进「连接 VTS 失败：…」。ctx 只约束连接与认证的等待：
// 首次授权要等用户在 VTS 弹窗里点「允许」，Python 那边没有超时，这里也不设固定
// 超时，完全由调用方的 ctx 决定（传 context.Background() 就是「一直等」）。
func (c *Client) Connect(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	conn, _, err := websocket.Dial(ctx, c.url, &websocket.DialOptions{})
	if err != nil {
		return fmt.Errorf("vts: 连接 %s 失败: %w", c.url, err)
	}
	// 原 websockets 客户端单条消息上限 1MiB；coder/websocket 默认只有 32KiB。
	// VTS 的普通回包很小，但表情多的模型 ExpressionStateResponse 可能超过 32KiB，
	// 被截断会表现为「读到的表情数为 0」，所以放宽到 4MiB。
	conn.SetReadLimit(readLimitBytes)

	c.mu.Lock()
	switch {
	case c.closed:
		c.mu.Unlock()
		_ = conn.Close(websocket.StatusGoingAway, "")
		return ErrClosed
	case c.conn != nil:
		c.mu.Unlock()
		_ = conn.Close(websocket.StatusGoingAway, "")
		return errors.New("vts: Client 已经连接过，请新建 Client（与 Python 每轮新建 VTSClient 一致）")
	}
	c.conn = conn
	c.mu.Unlock()

	// 常驻读协程：从这里开始 socket 的读端只归它。
	// 对应 Python 的 start_receiver()，但不再需要在每次 request() 前后停/启。
	go c.readLoop(conn)

	// 认证链路上任何一步失败都顺手收尾，避免留下一半打开的 socket。
	fail := func(err error) error {
		c.Close()
		return err
	}

	token := c.readToken()
	if token == "" {
		c.logf("未找到缓存 token，正在向 VTS 请求授权（请在弹窗点「允许」）……")
		resp, err := c.requestCtx(ctx, msgAuthenticationToken(), 0)
		if err != nil {
			return fail(fmt.Errorf("vts: 申请授权 token 失败: %w", err))
		}
		token = asString(dataField(resp, "authenticationToken"))
		if token == "" {
			// Python: "未获得 token，VTS 返回：" + json.dumps(resp, ensure_ascii=False)[:200]
			c.logf("未获得 token，VTS 返回：" + truncateRunes(jsonCompact(resp), 200))
			return fail(errors.New("vts: 未获得 token（VTS 可能拒绝了授权请求）"))
		}
		if err := os.WriteFile(c.tokenPath, []byte(token), 0o644); err != nil {
			// Python: "token 缓存写入失败（不影响本次运行）：" + str(e)
			c.logf("token 缓存写入失败（不影响本次运行）：" + err.Error())
		} else {
			c.logf("token 已缓存：" + c.tokenPath)
		}
	}

	resp, err := c.requestCtx(ctx, msgAuthentication(token), 0)
	if err != nil {
		// Python: "认证异常：" + str(e)，然后返回 False
		c.logf("认证异常：" + err.Error())
		return fail(fmt.Errorf("vts: 认证异常: %w", err))
	}
	auth, hasAuth := dataField(resp, "authenticated").(bool)
	if !hasAuth {
		// Python 里 data 缺 authenticated 会抛 KeyError，冒到 connect_and_auth 的
		// except Exception 分支，记的是「认证异常」而不是「认证失败」。
		c.logf("认证异常：响应里没有 data.authenticated")
		return fail(errors.New("vts: 认证响应缺少 data.authenticated"))
	}
	if !auth {
		c.logf("认证失败：token 可能被 VTS 拒绝，请删除缓存后重试：" + c.tokenPath)
		return fail(errors.New("vts: 认证失败（token 可能被 VTS 拒绝）"))
	}

	c.logf("认证成功：" + c.url)

	// 读取当前模型信息：Python 把这段包在 try 里，失败只记日志，不影响注入。
	mresp, merr := c.requestCtx(ctx, msgCurrentModel(), defaultRequestTimeout)
	if merr != nil {
		c.logf("读取当前模型失败（不影响注入）：" + merr.Error())
		return nil
	}
	c.modelMu.Lock()
	c.modelName = asString(dataField(mresp, "modelName"))
	c.modelID = asString(dataField(mresp, "modelID"))
	c.modelParams = asInt(dataField(mresp, "numberOfLive2DParameters"))
	c.modelMu.Unlock()
	return nil
}

// readToken 对应 Python connect_and_auth 里读 TOKEN_PATH 的那段：
// 文件不存在 / 读取失败 / 内容为空都当作「没有 token」。
func (c *Client) readToken() string {
	raw, err := os.ReadFile(c.tokenPath)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

// Close 对应 Python 的 stop_receiver() + close()：先让读协程和挂起请求退出，
// 再发 WebSocket close 帧（code 1000，reason "user closed"，与 pyvts.close 相同）。
//
// coder/websocket 的 Close 会做最多 5s 的关闭握手；对端一直不回 close 帧时，
// 这里最多等 closeWait 就返回，剩下的收尾交给库自己完成 —— 否则关引擎会卡 5 秒。
// 可以重复调用，只有第一次生效。
func (c *Client) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	conn := c.conn
	pending := c.pending
	c.pending = make(map[string]chan response)
	c.mu.Unlock()

	// 挂起的请求立刻收到「连接已关闭」，不用各自等到超时。
	for _, ch := range pending {
		select {
		case ch <- response{err: ErrClosed}:
		default:
		}
	}

	if conn == nil {
		return
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = conn.Close(websocket.StatusNormalClosure, "user closed")
	}()
	select {
	case <-done:
	case <-time.After(closeWait):
	}
	select {
	case <-c.readerDone:
	case <-time.After(readerExitWait):
	}
}

// readLoop 是常驻读协程，取代 Python 的 drain()。
//
// 它把 socket 里所有回包读出来，按 requestID 交给对应的 Request 等待方；
// 没人认领的回包（主要是 InjectParameterDataResponse）直接丢弃。
// Python 的 drain 只负责计数，Request 需要独占 recv，所以必须 _pause_receiver()；
// 这里读写彻底解耦，60fps 注入与表情/热键请求可以同时进行。
func (c *Client) readLoop(conn *websocket.Conn) {
	defer close(c.readerDone)
	for {
		// 不设读超时：Close 或对端断开时 Read 会返回错误，循环自然结束。
		typ, data, err := conn.Read(context.Background())
		if err != nil {
			c.failAll(fmt.Errorf("vts: 读取 WebSocket 失败: %w", err))
			return
		}
		c.recv.Add(1)
		if typ != websocket.MessageText {
			// VTS 只发文本帧；二进制帧没有 requestID，丢弃（仍计入 recv）。
			continue
		}
		var msg map[string]any
		if err := json.Unmarshal(data, &msg); err != nil {
			// 坏包不终止读循环（Python 的 json.loads 会抛异常，这里降级为丢弃）。
			continue
		}
		id := asString(msg["requestID"])
		if id == "" {
			continue
		}
		c.mu.Lock()
		ch := c.pending[id]
		c.mu.Unlock()
		if ch == nil {
			continue
		}
		select {
		case ch <- response{msg: msg}:
		default:
			// 同一个 requestID 理论上只来一条；重复的直接丢弃。
		}
	}
}

// failAll 把连接终止原因交给所有等待方，并让之后的新请求快速失败。
// 对应 Python 里 recv 抛异常后 request() 直接向上抛。
func (c *Client) failAll(err error) {
	c.mu.Lock()
	if c.connErr == nil {
		c.connErr = err
	}
	pending := c.pending
	c.pending = make(map[string]chan response)
	c.mu.Unlock()
	for _, ch := range pending {
		select {
		case ch <- response{err: err}:
		default:
		}
	}
}

// ModelInfo 返回 Connect 时读到的当前模型信息（Python STATE.set_status 的三个字段）。
// 注意：Python 展示时把空 modelName 兜底成 "VTS"，那是界面文案；这里返回原始值，
// 由界面决定要不要兜底。
func (c *Client) ModelInfo() (name, id string, params int) {
	c.modelMu.Lock()
	defer c.modelMu.Unlock()
	return c.modelName, c.modelID, c.modelParams
}

// Stats 对应 Python 的 _send_counter / _recv_counter：
// 发只统计注入（Python 的 request() 不增加 send 计数），收统计读到的每一条回包。
func (c *Client) Stats() (sent, recv int) {
	return int(c.sent.Load()), int(c.recv.Load())
}
