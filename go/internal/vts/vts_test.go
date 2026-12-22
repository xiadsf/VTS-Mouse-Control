package vts

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"vtsmc/internal/config"
	"vtsmc/internal/version"
)

// wireMsg 是假 VTS 收到的一条原始报文。
type wireMsg struct {
	raw string
	msg map[string]any
}

// fakeVTS 是一个最小可用的假 VTube Studio：收到什么就按 reply 回什么。
type fakeVTS struct {
	srv  *httptest.Server
	host string
	port int

	mu    sync.Mutex
	got   []wireMsg
	reply func(map[string]any) []map[string]any
}

// startFakeVTS 启动假 VTS；reply 返回 nil 表示「这条请求不回包」。
func startFakeVTS(t *testing.T, reply func(map[string]any) []map[string]any) *fakeVTS {
	t.Helper()
	f := &fakeVTS{reply: reply}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer conn.Close(websocket.StatusNormalClosure, "")
		ctx := context.Background()
		for {
			typ, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			if typ != websocket.MessageText {
				continue
			}
			var msg map[string]any
			if err := json.Unmarshal(data, &msg); err != nil {
				continue
			}
			f.mu.Lock()
			f.got = append(f.got, wireMsg{raw: string(data), msg: msg})
			replyFn := f.reply
			f.mu.Unlock()
			if replyFn == nil {
				continue
			}
			for _, out := range replyFn(msg) {
				buf, err := json.Marshal(out)
				if err != nil {
					return
				}
				if err := conn.Write(ctx, websocket.MessageText, buf); err != nil {
					return
				}
			}
		}
	}))
	t.Cleanup(f.srv.Close)
	host, portStr, err := net.SplitHostPort(strings.TrimPrefix(f.srv.URL, "http://"))
	if err != nil {
		t.Fatalf("解析假服务器地址失败: %v", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("解析假服务器端口失败: %v", err)
	}
	f.host, f.port = host, port
	return f
}

func (f *fakeVTS) rawMessages(messageType string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, 0, len(f.got))
	for _, w := range f.got {
		if asString(w.msg["messageType"]) == messageType {
			out = append(out, w.raw)
		}
	}
	return out
}

func (f *fakeVTS) count(messageType string) int { return len(f.rawMessages(messageType)) }

func (f *fakeVTS) waitRaw(messageType string, wait time.Duration) (string, bool) {
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		if raws := f.rawMessages(messageType); len(raws) > 0 {
			return raws[0], true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return "", false
}

func (f *fakeVTS) lastRaw(messageType string) (string, bool) {
	raws := f.rawMessages(messageType)
	if len(raws) == 0 {
		return "", false
	}
	return raws[len(raws)-1], true
}

func requestIDOf(msg map[string]any) string { return asString(msg["requestID"]) }

func responseMsg(reqID, messageType string, data map[string]any) map[string]any {
	return map[string]any{
		"apiName":     apiName,
		"apiVersion":  apiVersion,
		"requestID":   reqID,
		"messageType": messageType,
		"data":        data,
	}
}

// defaultReply 按真实 VTS 的 messageType 回包（注意热键表是复数 Hotkeys）。
// 注入也照真实 VTS 那样回 InjectParameterDataResponse（requestID 是 "SomeID"），
// 用来模拟 60fps 注入把 socket 塞满回包的情况。
func defaultReply(msg map[string]any) []map[string]any {
	id := requestIDOf(msg)
	switch asString(msg["messageType"]) {
	case "AuthenticationTokenRequest":
		return []map[string]any{responseMsg(id, "AuthenticationTokenResponse", map[string]any{
			"authenticationToken": "TOKEN-1",
		})}
	case "AuthenticationRequest":
		return []map[string]any{responseMsg(id, "AuthenticationResponse", map[string]any{
			"authenticated": true,
		})}
	case "CurrentModelRequest":
		return []map[string]any{responseMsg(id, "CurrentModelResponse", map[string]any{
			"modelLoaded":              true,
			"modelName":                "测试模型",
			"modelID":                  "model-1",
			"numberOfLive2DParameters": 42,
		})}
	case "InjectParameterDataRequest":
		return []map[string]any{responseMsg(id, "InjectParameterDataResponse", map[string]any{})}
	case "ExpressionStateRequest":
		return []map[string]any{responseMsg(id, "ExpressionStateResponse", map[string]any{
			"expressions": []any{map[string]any{"file": "smile.exp3.json", "active": true}},
		})}
	case "HotkeysInCurrentModelRequest":
		return []map[string]any{responseMsg(id, "HotkeysInCurrentModelResponse", map[string]any{
			"availableHotkeys": []any{map[string]any{"name": "开心", "hotkeyID": "hk-happy"}},
		})}
	case "ExpressionActivationRequest":
		return []map[string]any{responseMsg(id, "ExpressionActivationResponse", map[string]any{})}
	case "HotkeyTriggerRequest":
		return []map[string]any{responseMsg(id, "HotkeyTriggerResponse", map[string]any{})}
	}
	return nil
}

func connectTestClient(t *testing.T, f *fakeVTS, tokenPath string) *Client {
	t.Helper()
	cli := NewClient(config.Config{Connection: config.Connection{Host: f.host, Port: f.port}}, tokenPath,
		func(s string) { t.Log("vts log: " + s) })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := cli.Connect(ctx); err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(cli.Close)
	return cli
}

func decodeRaw(t *testing.T, raw string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("解析报文失败: %v\n%s", err, raw)
	}
	return m
}

func dataOf(t *testing.T, m map[string]any) map[string]any {
	t.Helper()
	d, ok := m["data"].(map[string]any)
	if !ok {
		t.Fatalf("报文没有 data 对象: %v", m)
	}
	return d
}

// TestInjectParamsWireFormat 逐字节比对注入报文：
// 字段名、字段顺序、weight=1、faceFound=true、mode=set 都必须与 pyvts 一致。
func TestInjectParamsWireFormat(t *testing.T) {
	f := startFakeVTS(t, defaultReply)
	cli := connectTestClient(t, f, filepath.Join(t.TempDir(), "vts_token.txt"))

	if err := cli.InjectParams([]string{"ParamAngleX", "ParamAngleY"}, []float64{30, -15}); err != nil {
		t.Fatalf("InjectParams: %v", err)
	}
	raw, ok := f.waitRaw("InjectParameterDataRequest", time.Second)
	if !ok {
		t.Fatal("假 VTS 没有收到注入请求")
	}
	want := `{"apiName":"VTubeStudioPublicAPI","apiVersion":"1.0","requestID":"SomeID","messageType":"InjectParameterDataRequest","data":{"faceFound":true,"mode":"set","parameterValues":[{"id":"ParamAngleX","weight":1,"value":30},{"id":"ParamAngleY","weight":1,"value":-15}]}}`
	if raw != want {
		t.Fatalf("注入报文与 pyvts 不一致:\n got: %s\nwant: %s", raw, want)
	}
	if sent, _ := cli.Stats(); sent != 1 {
		t.Errorf("Stats().sent = %d，应为 1（注入才计数）", sent)
	}

	// names 比 values 长时 Python 会 IndexError，这里必须直接报错而不是悄悄截断。
	if err := cli.InjectParams([]string{"A", "B"}, []float64{1}); err == nil {
		t.Error("参数数量不匹配时应返回错误")
	}
}

// TestRequestDiscardsStaleInjectResponses 复刻 Python 注释里的故障场景：
// 请求发出后 socket 里先堆着过期的 InjectParameterDataResponse，
// 只有唯一 requestID 匹配的那条才是本次响应。
func TestRequestDiscardsStaleInjectResponses(t *testing.T) {
	stale := func() []map[string]any {
		return []map[string]any{
			responseMsg("SomeID", "InjectParameterDataResponse", map[string]any{}),
			responseMsg("SomeID", "InjectParameterDataResponse", map[string]any{}),
			responseMsg("SomeID", "InjectParameterDataResponse", map[string]any{}),
		}
	}
	f := startFakeVTS(t, func(msg map[string]any) []map[string]any {
		if asString(msg["messageType"]) == "ExpressionStateRequest" {
			// 先回过期注入回包，再回本次请求的响应。
			return append(stale(), responseMsg(requestIDOf(msg), "ExpressionStateResponse", map[string]any{
				"expressions": []any{map[string]any{"file": "a.exp3.json", "active": true}},
			}))
		}
		return defaultReply(msg)
	})
	cli := connectTestClient(t, f, filepath.Join(t.TempDir(), "vts_token.txt"))

	resp, err := cli.ListExpressions()
	if err != nil {
		t.Fatalf("ListExpressions: %v", err)
	}
	arr, _ := dataOf(t, resp)["expressions"].([]any)
	if len(arr) != 1 {
		t.Fatalf("expressions = %v，应为 1 条（过期回包必须被丢弃）", arr)
	}
	if _, recv := cli.Stats(); recv < 4 {
		t.Errorf("recv = %d，过期回包也应计入收包数", recv)
	}
}

// TestRequestUsesUniqueRequestID 验证不再使用 pyvts 默认的 "SomeID"，
// 且两条请求的 requestID 互不相同。
func TestRequestUsesUniqueRequestID(t *testing.T) {
	f := startFakeVTS(t, defaultReply)
	cli := connectTestClient(t, f, filepath.Join(t.TempDir(), "vts_token.txt"))
	for i := 0; i < 2; i++ {
		if _, err := cli.ListExpressions(); err != nil {
			t.Fatalf("ListExpressions: %v", err)
		}
	}
	raws := f.rawMessages("ExpressionStateRequest")
	if len(raws) != 2 {
		t.Fatalf("ExpressionStateRequest 次数 = %d，应为 2", len(raws))
	}
	id1 := asString(decodeRaw(t, raws[0])["requestID"])
	id2 := asString(decodeRaw(t, raws[1])["requestID"])
	if id1 == id2 {
		t.Errorf("两次请求 requestID 相同: %q", id1)
	}
	if !strings.HasPrefix(id1, "vtsplugin-") {
		t.Errorf("requestID = %q，应以 vtsplugin- 开头（与 Python 的格式一致）", id1)
	}
}

// TestRequestTimeoutReportsDiscarded 验证超时错误文案与「已丢弃 N 条」计数。
func TestRequestTimeoutReportsDiscarded(t *testing.T) {
	f := startFakeVTS(t, func(msg map[string]any) []map[string]any {
		if asString(msg["messageType"]) == "ExpressionStateRequest" {
			// 等一小会儿再写，保证客户端已经开始计时，过期的两条一定会被计入丢弃。
			time.Sleep(30 * time.Millisecond)
			return []map[string]any{
				responseMsg("SomeID", "InjectParameterDataResponse", map[string]any{}),
				responseMsg("SomeID", "InjectParameterDataResponse", map[string]any{}),
			}
		}
		return defaultReply(msg)
	})
	cli := connectTestClient(t, f, filepath.Join(t.TempDir(), "vts_token.txt"))

	_, err := cli.Request(msgExpressionState(), 250*time.Millisecond)
	if err == nil {
		t.Fatal("没有回包时应超时")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("超时错误应可被 errors.Is(DeadlineExceeded) 识别，实际: %v", err)
	}
	want := "等待 ExpressionStateRequest 回包超时（已丢弃 2 条无关回包）"
	if err.Error() != want {
		t.Errorf("超时文案 = %q，应为 %q", err.Error(), want)
	}
}

// TestRequestSurvivesConcurrentInjections 对应「写与读要能并发」：
// 注入不停地发（并被 VTS 回 InjectParameterDataResponse），同时一个请求在等回包。
func TestRequestSurvivesConcurrentInjections(t *testing.T) {
	f := startFakeVTS(t, func(msg map[string]any) []map[string]any {
		if asString(msg["messageType"]) == "ExpressionStateRequest" {
			time.Sleep(120 * time.Millisecond) // 让注入在等待期间持续发生
		}
		return defaultReply(msg)
	})
	cli := connectTestClient(t, f, filepath.Join(t.TempDir(), "vts_token.txt"))

	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			if err := cli.InjectParams([]string{"ParamAngleX"}, []float64{1}); err != nil {
				t.Errorf("并发注入失败: %v", err)
				return
			}
			time.Sleep(2 * time.Millisecond)
		}
	}()

	resp, err := cli.ListExpressions()
	close(stop)
	wg.Wait()
	if err != nil {
		t.Fatalf("注入并发期间 ListExpressions 失败: %v", err)
	}
	if arr, _ := dataOf(t, resp)["expressions"].([]any); len(arr) != 1 {
		t.Fatalf("expressions = %v，应为 1 条", arr)
	}
}

// TestRequestDoesNotMutateCallerMessage 验证 Request 复制消息（Python 也是 dict(msg)）。
func TestRequestDoesNotMutateCallerMessage(t *testing.T) {
	f := startFakeVTS(t, defaultReply)
	cli := connectTestClient(t, f, filepath.Join(t.TempDir(), "vts_token.txt"))
	msg := msgExpressionState()
	if _, err := cli.Request(msg, time.Second); err != nil {
		t.Fatalf("Request: %v", err)
	}
	if got := asString(msg["requestID"]); got != pyvtsDefaultRequestID {
		t.Errorf("调用方消息被改写: requestID = %q", got)
	}
}

// TestApplyEmotionExpressionChannel 对应 Python 的 expression 通道：
// data.active + data.expressionFile，激活和关闭都要发。
func TestApplyEmotionExpressionChannel(t *testing.T) {
	f := startFakeVTS(t, defaultReply)
	cli := connectTestClient(t, f, filepath.Join(t.TempDir(), "vts_token.txt"))
	cfg := config.Config{Emotion: config.Emotion{
		Channel:       "expression",
		ReleaseOnEnd:  true,
		ExpressionMap: map[string]string{"emotion-happy": "happy.exp3.json"},
	}}

	ok, why := cli.ApplyEmotion(cfg, "emotion-happy", true)
	if !ok || why != "expression" {
		t.Fatalf("ApplyEmotion(on) = (%v, %q)", ok, why)
	}
	raw, found := f.lastRaw("ExpressionActivationRequest")
	if !found {
		t.Fatal("没有发 ExpressionActivationRequest")
	}
	d := dataOf(t, decodeRaw(t, raw))
	if d["active"] != true {
		t.Errorf("data.active = %v，应为 true", d["active"])
	}
	if asString(d["expressionFile"]) != "happy.exp3.json" {
		t.Errorf("data.expressionFile = %v", d["expressionFile"])
	}

	if ok, why := cli.ApplyEmotion(cfg, "emotion-happy", false); !ok || why != "expression" {
		t.Fatalf("ApplyEmotion(off) = (%v, %q)", ok, why)
	}
	raw, _ = f.lastRaw("ExpressionActivationRequest")
	if d := dataOf(t, decodeRaw(t, raw)); d["active"] != false {
		t.Errorf("关闭时 data.active = %v，应为 false", d["active"])
	}

	// 未配置映射：不发任何请求。
	before := f.count("ExpressionActivationRequest")
	if ok, why := cli.ApplyEmotion(cfg, "emotion-angry", true); ok || why != "未配置映射" {
		t.Errorf("未配置映射 = (%v, %q)", ok, why)
	}
	if after := f.count("ExpressionActivationRequest"); after != before {
		t.Errorf("未配置映射不应发请求，次数 %d -> %d", before, after)
	}

	// channel=params：由引擎用参数近似，不发 VTS 请求。
	cfgParams := cfg
	cfgParams.Emotion.Channel = "params"
	if ok, why := cli.ApplyEmotion(cfgParams, "emotion-happy", true); ok || why != "channel=params" {
		t.Errorf("channel=params = (%v, %q)", ok, why)
	}
}

// TestApplyEmotionHotkeyChannel 对应 Python 的 hotkey 通道：
// 名字先解析成 hotkeyID，热键表只读一次（缓存），查不到就原样当 ID。
func TestApplyEmotionHotkeyChannel(t *testing.T) {
	f := startFakeVTS(t, defaultReply)
	cli := connectTestClient(t, f, filepath.Join(t.TempDir(), "vts_token.txt"))
	cfg := config.Config{Emotion: config.Emotion{
		Channel:       "hotkey",
		ExpressionMap: map[string]string{"emotion-happy": "开心"},
	}}

	ok, why := cli.ApplyEmotion(cfg, "emotion-happy", true)
	if !ok || why != "hotkey" {
		t.Fatalf("ApplyEmotion(hotkey) = (%v, %q)", ok, why)
	}
	raw, found := f.lastRaw("HotkeyTriggerRequest")
	if !found {
		t.Fatal("没有发 HotkeyTriggerRequest")
	}
	if got := asString(dataOf(t, decodeRaw(t, raw))["hotkeyID"]); got != "hk-happy" {
		t.Errorf("hotkeyID = %q，应为解析后的 hk-happy", got)
	}

	// 第二次应命中缓存，不再请求热键表。
	if ok, _ := cli.ApplyEmotion(cfg, "emotion-happy", false); !ok {
		t.Fatal("第二次 ApplyEmotion 失败")
	}
	if n := f.count("HotkeysInCurrentModelRequest"); n != 1 {
		t.Errorf("热键表应只读一次，实际 %d 次", n)
	}

	// 表里没有的名字：原样当 hotkeyID 发（Python 的 or name_or_id）。
	cfg2 := config.Config{Emotion: config.Emotion{
		Channel:       "hotkey",
		ExpressionMap: map[string]string{"x": "not-in-list"},
	}}
	if ok, _ := cli.ApplyEmotion(cfg2, "x", true); !ok {
		t.Fatal("未知热键名应原样发送")
	}
	raw, _ = f.lastRaw("HotkeyTriggerRequest")
	if got := asString(dataOf(t, decodeRaw(t, raw))["hotkeyID"]); got != "not-in-list" {
		t.Errorf("未知热键 hotkeyID = %q，应为原字符串", got)
	}
}

// TestApplyEmotionErrorID 验证 errorID 的失败文案与 Python 一致：
// "errorID %s（%s）"，其中的 message 取顶层 message 字段。
func TestApplyEmotionErrorID(t *testing.T) {
	f := startFakeVTS(t, func(msg map[string]any) []map[string]any {
		if asString(msg["messageType"]) == "ExpressionActivationRequest" {
			return []map[string]any{{
				"apiName":     apiName,
				"apiVersion":  apiVersion,
				"requestID":   requestIDOf(msg),
				"messageType": "ExpressionActivationResponse",
				"data":        map[string]any{"errorID": 1},
				"message":     "表达式不存在",
			}}
		}
		return defaultReply(msg)
	})
	cli := connectTestClient(t, f, filepath.Join(t.TempDir(), "vts_token.txt"))
	cfg := config.Config{Emotion: config.Emotion{
		Channel:       "expression",
		ExpressionMap: map[string]string{"emotion-happy": "missing.exp3.json"},
	}}
	ok, why := cli.ApplyEmotion(cfg, "emotion-happy", true)
	if ok {
		t.Fatal("有 errorID 时应返回失败")
	}
	if want := "errorID 1（表达式不存在）"; why != want {
		t.Errorf("失败文案 = %q，应为 %q", why, want)
	}
}

// TestConnectAuthFlowAndTokenCache 覆盖 connect_and_auth 的完整链路：
// 申请 token → 落盘 → 认证 → 读模型；第二次直接用缓存 token，不再申请。
func TestConnectAuthFlowAndTokenCache(t *testing.T) {
	f := startFakeVTS(t, defaultReply)
	tokenPath := filepath.Join(t.TempDir(), "vts_token.txt")
	cli := connectTestClient(t, f, tokenPath)

	raw, ok := f.waitRaw("AuthenticationTokenRequest", time.Second)
	if !ok {
		t.Fatal("没有发 AuthenticationTokenRequest")
	}
	d := dataOf(t, decodeRaw(t, raw))
	if got := asString(d["pluginName"]); got != version.AppName {
		t.Errorf("pluginName = %q，应为 %q", got, version.AppName)
	}
	if got := asString(d["pluginDeveloper"]); got != version.AppAuthor {
		t.Errorf("pluginDeveloper = %q，应为 %q", got, version.AppAuthor)
	}
	if _, has := d["pluginIcon"]; has {
		t.Error("原实现没有 pluginIcon，报文里不应出现")
	}

	rawAuth, ok := f.waitRaw("AuthenticationRequest", time.Second)
	if !ok {
		t.Fatal("没有发 AuthenticationRequest")
	}
	if got := asString(dataOf(t, decodeRaw(t, rawAuth))["authenticationToken"]); got != "TOKEN-1" {
		t.Errorf("AuthenticationRequest token = %q", got)
	}

	if b, err := os.ReadFile(tokenPath); err != nil {
		t.Fatalf("token 没有落盘: %v", err)
	} else if string(b) != "TOKEN-1" {
		t.Errorf("token 文件内容 = %q，应为 TOKEN-1", string(b))
	}

	name, id, params := cli.ModelInfo()
	if name != "测试模型" || id != "model-1" || params != 42 {
		t.Errorf("ModelInfo = (%q, %q, %d)，应为 (测试模型, model-1, 42)", name, id, params)
	}
	if sent, _ := cli.Stats(); sent != 0 {
		t.Errorf("Connect 不应计入注入发送数，sent = %d", sent)
	}

	// 第二次连接：已有 token，不再申请授权。
	f2 := startFakeVTS(t, defaultReply)
	cli2 := connectTestClient(t, f2, tokenPath)
	if n := f2.count("AuthenticationTokenRequest"); n != 0 {
		t.Errorf("已有缓存 token 时不应再申请，实际 %d 次", n)
	}
	rawAuth2, ok := f2.waitRaw("AuthenticationRequest", time.Second)
	if !ok {
		t.Fatal("第二次连接没有发 AuthenticationRequest")
	}
	if got := asString(dataOf(t, decodeRaw(t, rawAuth2))["authenticationToken"]); got != "TOKEN-1" {
		t.Errorf("第二次连接用的 token = %q，应来自缓存", got)
	}
	if name, _, _ := cli2.ModelInfo(); name != "测试模型" {
		t.Errorf("第二次连接 ModelInfo.name = %q", name)
	}
}

// TestConnectTwiceRejected 保证重复 Connect 不会泄漏第二个读协程。
func TestConnectTwiceRejected(t *testing.T) {
	f := startFakeVTS(t, defaultReply)
	cli := connectTestClient(t, f, filepath.Join(t.TempDir(), "vts_token.txt"))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := cli.Connect(ctx); err == nil {
		t.Fatal("同一个 Client 第二次 Connect 应报错")
	}
}

// TestCloseUnblocksPendingRequest 验证 Close 不会让挂起请求等到超时。
func TestCloseUnblocksPendingRequest(t *testing.T) {
	f := startFakeVTS(t, func(msg map[string]any) []map[string]any {
		if asString(msg["messageType"]) == "ExpressionStateRequest" {
			return nil // 永不应答
		}
		return defaultReply(msg)
	})
	cli := connectTestClient(t, f, filepath.Join(t.TempDir(), "vts_token.txt"))

	errc := make(chan error, 1)
	go func() {
		_, err := cli.Request(msgExpressionState(), 10*time.Second)
		errc <- err
	}()
	time.Sleep(100 * time.Millisecond)

	closed := make(chan struct{})
	go func() {
		cli.Close()
		close(closed)
	}()
	select {
	case <-closed:
	case <-time.After(3 * time.Second):
		t.Fatal("Close 超时（关闭握手卡住）")
	}

	select {
	case err := <-errc:
		if err == nil {
			t.Fatal("Close 后挂起请求应返回错误")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close 后挂起请求没有被唤醒")
	}
}
