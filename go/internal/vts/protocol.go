package vts

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/coder/websocket"
	"vtsmc/internal/version"
)

const (
	// apiName / apiVersion 来自 pyvts/config.py 的 vts_api；VTS 只认这两个值。
	apiName    = "VTubeStudioPublicAPI"
	apiVersion = "1.0"

	// pyvtsDefaultRequestID 是 pyvts VTSRequest.BaseRequest 的默认 requestID。
	// 60fps 注入沿用 "SomeID"（Python 的 send() 走的也是这个默认值）；
	// Request 会把它覆盖成唯一的 vtsplugin-<毫秒>-<序号>，两者不会撞号。
	pyvtsDefaultRequestID = "SomeID"

	// defaultRequestTimeout 对应 Python request(msg, timeout=5.0)。
	defaultRequestTimeout = 5 * time.Second
	// injectWriteTimeout 是注入写的上界。Python 的 await websocket.send 没有超时，
	// 但对端不读时必须给 Go 侧一个上界，否则 60fps 主循环会被一次写卡死。
	injectWriteTimeout = 5 * time.Second
	// readLimitBytes 比 coder/websocket 默认的 32KiB 宽松：表情很多的模型
	// ExpressionStateResponse 可能超过 32KiB，被截断会表现为「表情数恒为 0」。
	readLimitBytes = 4 << 20
	// closeWait / readerExitWait 是 Close 的收尾上界（见 Close 注释）。
	closeWait      = 2 * time.Second
	readerExitWait = time.Second
)

// baseRequest 对应 pyvts VTSRequest.BaseRequest：固定五字段，
// requestID 先填 pyvts 的默认值（Request 发包前会覆盖）。
func baseRequest(messageType string, data any) map[string]any {
	return map[string]any{
		"apiName":     apiName,
		"apiVersion":  apiVersion,
		"requestID":   pyvtsDefaultRequestID,
		"messageType": messageType,
		"data":        data,
	}
}

// msgAuthenticationToken 对应 pyvts VTSRequest.authentication_token()。
// pyvts 只在 plugin_icon 非 None 时才加 pluginIcon；原实现没设图标，所以这里也没有。
func msgAuthenticationToken() map[string]any {
	return baseRequest("AuthenticationTokenRequest", map[string]any{
		"pluginName":      version.AppName,
		"pluginDeveloper": version.AppAuthor,
	})
}

// msgAuthentication 对应 pyvts VTSRequest.authentication(token)。
func msgAuthentication(token string) map[string]any {
	return baseRequest("AuthenticationRequest", map[string]any{
		"pluginName":          version.AppName,
		"pluginDeveloper":     version.AppAuthor,
		"authenticationToken": token,
	})
}

// msgCurrentModel 对应 Python connect_and_auth 里手写的 CurrentModelRequest：
// 原实现这条消息没有 data 字段，所以这里也不带（不是 null）。
func msgCurrentModel() map[string]any {
	return map[string]any{
		"apiName":     apiName,
		"apiVersion":  apiVersion,
		"requestID":   "model",
		"messageType": "CurrentModelRequest",
	}
}

// msgExpressionState 对应 Python list_expressions()：data.details=true。
func msgExpressionState() map[string]any {
	return baseRequest("ExpressionStateRequest", map[string]any{"details": true})
}

// msgHotkeyList 对应 pyvts VTSRequest.requestHotKeyList()：
// BaseRequest("HotkeysInCurrentModelRequest")，data 为 None（JSON 里是 null）。
// 注意是复数 Hotkeys：真实 VTS 与 pyvts 都用这个名字（不是 HotkeyListRequest）。
func msgHotkeyList() map[string]any {
	return baseRequest("HotkeysInCurrentModelRequest", nil)
}

// msgTriggerHotkey 对应 pyvts VTSRequest.requestTriggerHotKey(hotkeyID)。
// pyvts 的 itemInstanceID 参数在 Python 版里没用到，所以不发送。
func msgTriggerHotkey(hotkeyID string) map[string]any {
	return baseRequest("HotkeyTriggerRequest", map[string]any{"hotkeyID": hotkeyID})
}

// msgSetExpression 对应 Python set_expression()。字段名已实测：
// data.active + data.expressionFile（camelCase），返回 ExpressionActivationResponse，
// 成功时没有 errorID。
func msgSetExpression(active bool, expressionFile string) map[string]any {
	return baseRequest("ExpressionActivationRequest", map[string]any{
		"active":         active,
		"expressionFile": expressionFile,
	})
}

// timeoutError 让超时错误既保留 Python 的中文文案（Error()），
// 又能被 errors.Is(err, context.DeadlineExceeded) 识别。
type timeoutError struct{ msg string }

func (e *timeoutError) Error() string { return e.msg }

func (e *timeoutError) Is(target error) bool { return target == context.DeadlineExceeded }

// Request 发一条请求并等回包，对应 Python 的 VTSClient.request()（main.py 2115-2153）。
//
// 原实现的两个实测修复在 Go 里的对应做法：
//
//  1. 每条请求都带唯一 requestID（vtsplugin-<毫秒>-<序号>，VTS 原样回显）。
//     Python 注释记录的故障是：60fps 注入会往 socket 缓冲里堆满
//     InjectParameterDataResponse，pyvts 的 request() 只 recv() 一次，取到的是
//     过期注入回包而不是本次响应 —— 表现为 list_expressions / list_hotkeys
//     恒为 0 个，且热键请求与注入共用默认 requestID "SomeID"。这里靠唯一 ID 免疫。
//
//  2. 注入是单向发送、不等回包；Request 通过挂起表只被自己那次请求的回包唤醒，
//     其余回包（注入回包、过期回包）由读协程丢弃，只计入 Stats() 的 recv。
//
// 与 Python 的唯一有意差异：Python 除了 requestID 还用
// resp.messageType == expect_type 兜底匹配。Go 只按 requestID 匹配 ——
// requestID 已经唯一，按类型兜底反而可能把「另一条同类型请求的回包」认成自己的；
// 兜底只在 VTS 不回显 requestID 时才有用，而实测是回显的。
// 超时错误文案保留 Python 原文：等待 %s 回包超时（已丢弃 %d 条无关回包）。
//
// timeout <= 0 时按 Python 的默认 5s 处理（Python request(timeout=5.0)）。
func (c *Client) Request(msg map[string]any, timeout time.Duration) (map[string]any, error) {
	if timeout <= 0 {
		timeout = defaultRequestTimeout
	}
	return c.requestCtx(context.Background(), msg, timeout)
}

// requestCtx 是 Request 的实现；额外的 ctx 服务于认证阶段「没有固定超时、只受调用方
// ctx 约束」的等待。timeout > 0 时同时限制写与等待，timeout <= 0 表示只受 ctx 约束。
func (c *Client) requestCtx(ctx context.Context, msg map[string]any, timeout time.Duration) (map[string]any, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	// 复制一份再改 requestID：Python 也是 req = dict(msg)，不改调用方传进来的 dict。
	req := make(map[string]any, len(msg)+1)
	for k, v := range msg {
		req[k] = v
	}
	wantType := asString(req["messageType"])
	id := fmt.Sprintf("vtsplugin-%d-%d", time.Now().UnixMilli(), c.reqSeq.Add(1))
	req["requestID"] = id

	payload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("vts: 序列化 %s 失败: %w", wantType, err)
	}

	ch := make(chan response, 1)
	c.mu.Lock()
	switch {
	case c.closed:
		c.mu.Unlock()
		return nil, ErrClosed
	case c.conn == nil:
		c.mu.Unlock()
		return nil, ErrNotConnected
	case c.connErr != nil:
		connErr := c.connErr
		c.mu.Unlock()
		return nil, connErr
	}
	conn := c.conn
	c.pending[id] = ch
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
	}()

	if timeout > 0 {
		wctx, cancel := context.WithTimeout(ctx, timeout)
		err = conn.Write(wctx, websocket.MessageText, payload)
		cancel()
	} else {
		err = conn.Write(ctx, websocket.MessageText, payload)
	}
	if err != nil {
		return nil, fmt.Errorf("vts: 发送 %s 失败: %w", wantType, err)
	}

	// 记录等待起点的收包数，用来复刻 Python 超时文案里的「已丢弃 N 条」。
	start := c.recv.Load()
	label := wantType
	if label == "" {
		label = "请求" // Python: want_type or "请求"
	}
	var timerC <-chan time.Time
	if timeout > 0 {
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		timerC = timer.C
	}
	select {
	case r := <-ch:
		if r.err != nil {
			return nil, r.err
		}
		return r.msg, nil
	case <-timerC:
		discarded := int(c.recv.Load() - start)
		return nil, &timeoutError{msg: fmt.Sprintf("等待 %s 回包超时（已丢弃 %d 条无关回包）", label, discarded)}
	case <-ctx.Done():
		return nil, fmt.Errorf("等待 %s 回包被取消: %w", label, ctx.Err())
	}
}

// injectParameter 对应 parameterValues 里的一项（pyvts: {"id", "weight", "value"}）。
type injectParameter struct {
	ID     string  `json:"id"`
	Weight float64 `json:"weight"`
	Value  float64 `json:"value"`
}

// injectData / injectRequest 的字段顺序刻意与 Python dict 的字面顺序一致：
// faceFound / mode / parameterValues，外层 apiName / apiVersion / requestID /
// messageType / data。VTS 不关心顺序，但这样线上报文与 Python 版逐字节同构，
// 便于抓包对照和回归测试。
type injectData struct {
	FaceFound       bool              `json:"faceFound"`
	Mode            string            `json:"mode"`
	ParameterValues []injectParameter `json:"parameterValues"`
}

type injectRequest struct {
	APIName     string     `json:"apiName"`
	APIVersion  string     `json:"apiVersion"`
	RequestID   string     `json:"requestID"`
	MessageType string     `json:"messageType"`
	Data        injectData `json:"data"`
}

// InjectParams 对应 Python 的 send() + send_params()：
// vts.vts_request.requestSetMultiParameterValue(names, values, weight=1,
// face_found=True, mode="set")，然后只发不等回包。
//
// 这是 60fps 热路径：不登记请求、不等待回包，每帧只做一次紧凑 JSON 编码 + 一次
// WebSocket 写 + 一个原子计数。parameterValues 切片和序列化缓冲都复用（见下方
// injectMu），不重建 map。VTS 对每次注入都会回一条 InjectParameterDataResponse，
// 这些回包由后台读协程丢弃（见 readLoop）。
//
// faceFound=true 告诉 VTS「人脸已找到」，避免 VTS 因为没有摄像头把参数判定成
// tracking lost；mode="set" 是覆盖而不是累加。
func (c *Client) InjectParams(names []string, values []float64) error {
	if len(values) < len(names) {
		// Python 的 requestSetMultiParameterValue 用 values[i] 索引，values 短了
		// 会抛 IndexError；这里等价地直接报错（多出来的 values 原实现会忽略）。
		return fmt.Errorf("vts: 注入参数数量不匹配（names=%d, values=%d）", len(names), len(values))
	}
	c.mu.Lock()
	conn := c.conn
	closed := c.closed
	c.mu.Unlock()
	if closed {
		return ErrClosed
	}
	if conn == nil {
		return ErrNotConnected
	}

	c.injectMu.Lock()
	defer c.injectMu.Unlock()
	params := c.injectParams[:0]
	for i, name := range names {
		params = append(params, injectParameter{ID: name, Weight: 1, Value: values[i]})
	}
	if params == nil {
		// 空参数列表也要序列化成 []（Python 的列表推导结果是空 list，不是 null）。
		params = []injectParameter{}
	}
	c.injectParams = params
	req := injectRequest{
		APIName:     apiName,
		APIVersion:  apiVersion,
		RequestID:   pyvtsDefaultRequestID,
		MessageType: "InjectParameterDataRequest",
		Data: injectData{
			FaceFound:       true,
			Mode:            "set",
			ParameterValues: params,
		},
	}
	c.injectBuf.Reset()
	if err := c.injectEnc.Encode(&req); err != nil {
		return fmt.Errorf("vts: 序列化注入请求失败: %w", err)
	}
	payload := c.injectBuf.Bytes()
	if n := len(payload); n > 0 && payload[n-1] == 0x0a {
		payload = payload[:n-1] // json.Encoder 会补一个换行；Python 的 json.dumps 没有
	}
	ctx, cancel := context.WithTimeout(context.Background(), injectWriteTimeout)
	defer cancel()
	if err := conn.Write(ctx, websocket.MessageText, payload); err != nil {
		return fmt.Errorf("vts: 注入参数发送失败: %w", err)
	}
	c.sent.Add(1) // Python 在 await send 之后才 _send_counter += 1（request() 不算发）
	return nil
}

// ListExpressions 对应 Python list_expressions()：ExpressionStateRequest + details。
func (c *Client) ListExpressions() (map[string]any, error) {
	return c.Request(msgExpressionState(), defaultRequestTimeout)
}

// ListHotkeys 对应 Python list_hotkeys()。
func (c *Client) ListHotkeys() (map[string]any, error) {
	return c.Request(msgHotkeyList(), defaultRequestTimeout)
}

// SetExpression 对应 Python set_expression()：直接激活 / 关闭某个 .exp3.json。
// 主引擎不直接调用它（都走 ApplyEmotion），保留导出是为了和 Python 的方法一一对应。
func (c *Client) SetExpression(active bool, expressionFile string) (map[string]any, error) {
	return c.Request(msgSetExpression(active, expressionFile), defaultRequestTimeout)
}

// TriggerHotkey 对应 Python trigger_hotkey()：ToggleExpression 是「切换」语义，
// 再次触发即关闭。
func (c *Client) TriggerHotkey(hotkeyID string) (map[string]any, error) {
	return c.Request(msgTriggerHotkey(hotkeyID), defaultRequestTimeout)
}

// dataField 对应 Python 的 (resp or {}).get("data", {}).get(key)。
func dataField(resp map[string]any, key string) any {
	if resp == nil {
		return nil
	}
	d, ok := resp["data"].(map[string]any)
	if !ok {
		return nil
	}
	return d[key]
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

// asInt 把 JSON 数字转成 int（Python: int(d.get(...) or 0)）。
func asInt(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return 0
	}
}

// isTruthy 复刻 Python 的 if err:（errorID 可能是数字 0，Python 里 0 是假值）。
func isTruthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case float64:
		return x != 0
	case int:
		return x != 0
	case int64:
		return x != 0
	case map[string]any:
		return len(x) > 0
	case []any:
		return len(x) > 0
	default:
		return true
	}
}

// jsonCompact 把一个回包压成单行 JSON 用于日志。
// Python 用 json.dumps(resp, ensure_ascii=False)（分隔符带空格），这里用 encoding/json
// 的紧凑格式；内容相同，只是日志里的空格不同。
func jsonCompact(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// truncateRunes 对应 Python 的 [:200]：按字符而不是字节截断，不会截出半个 UTF-8。
func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
