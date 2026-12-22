// Package vtstest 提供一个假的 VTube Studio WebSocket 服务器，
// 用于在没有 VTS 的情况下验证协议客户端与引擎注入。
package vtstest

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// Injection 是一次参数注入记录。
type Injection struct {
	FaceFound bool
	Mode      string
	Weight    float64
	Values    map[string]float64
}

// Server 是假 VTS 服务端。
type Server struct {
	URL       string
	Token     string
	ModelName string

	mu          sync.Mutex
	injections  []Injection
	requests    map[string]int
	expressions []map[string]any
	hotkeys     []map[string]any
	closed      chan struct{}
	srv         *http.Server
}

// Start 启动假服务器，测试结束时自动关闭。
func Start(t *testing.T) *Server {
	t.Helper()
	s := &Server{
		Token:     "test-token-123",
		ModelName: "测试模型",
		requests:  map[string]int{},
		expressions: []map[string]any{
			{"file": "smile.exp3.json", "active": false},
			{"file": "angry.exp3.json", "active": false},
		},
		hotkeys: []map[string]any{
			{"name": "开心", "hotkeyID": "hk-happy", "type": "ToggleExpression"},
			{"name": "重置", "hotkeyID": "hk-reset", "type": "RemoveAllExpressions"},
		},
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handle)
	s.srv = &http.Server{Handler: mux}
	go func() { _ = s.srv.Serve(ln) }()
	s.URL = "ws://" + ln.Addr().String()
	t.Cleanup(func() { _ = s.srv.Close() })
	return s
}

// Port 返回监听的端口号。
func (s *Server) Port() int {
	_, p, _ := net.SplitHostPort(s.URL[len("ws://"):])
	n := 0
	for _, c := range p {
		n = n*10 + int(c-'0')
	}
	return n
}

// Injections 返回已接收的参数注入。
func (s *Server) Injections() []Injection {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Injection, len(s.injections))
	copy(out, s.injections)
	return out
}

// LastInjection 返回最后一次注入。
func (s *Server) LastInjection() (Injection, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.injections) == 0 {
		return Injection{}, false
	}
	return s.injections[len(s.injections)-1], true
}

// Count 返回某类请求的计数。
func (s *Server) Count(messageType string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests[messageType]
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	defer c.Close(websocket.StatusNormalClosure, "")
	ctx := context.Background()
	for {
		_, data, err := c.Read(ctx)
		if err != nil {
			return
		}
		var msg map[string]any
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}
		mt, _ := msg["messageType"].(string)
		reqID, _ := msg["requestID"].(string)
		s.mu.Lock()
		s.requests[mt]++
		s.mu.Unlock()

		if resp := s.reply(mt, reqID, msg); resp != nil {
			buf, _ := json.Marshal(resp)
			if err := c.Write(ctx, websocket.MessageText, buf); err != nil {
				return
			}
		}
	}
}

var respType = map[string]string{
	"AuthenticationTokenRequest":   "AuthenticationTokenResponse",
	"AuthenticationRequest":        "AuthenticationResponse",
	"CurrentModelRequest":          "CurrentModelResponse",
	"InjectParameterDataRequest":   "InjectParameterDataResponse",
	"ExpressionStateRequest":       "ExpressionStateResponse",
	"HotkeysInCurrentModelRequest": "HotkeysInCurrentModelResponse",
	"ExpressionActivationRequest":  "ExpressionActivationResponse",
	"HotkeyTriggerRequest":         "HotkeyTriggerResponse",
	"APIStateRequest":              "APIStateResponse",
}

func (s *Server) reply(mt, reqID string, msg map[string]any) map[string]any {
	data := msg["data"]
	if data == nil {
		data = map[string]any{}
	}
	d, _ := data.(map[string]any)
	out := map[string]any{
		"apiName":     "VTubeStudioPublicAPI",
		"apiVersion":  "1.0",
		"requestID":   reqID,
		"messageType": respType[mt],
	}
	switch mt {
	case "APIStateRequest":
		out["data"] = map[string]any{"active": true, "vTubeStudioVersion": "1.32.0", "currentSessionAuthenticated": true}
	case "AuthenticationTokenRequest":
		out["data"] = map[string]any{"authenticationToken": s.Token}
	case "AuthenticationRequest":
		tok, _ := d["authenticationToken"].(string)
		ok := tok == s.Token
		out["data"] = map[string]any{"authenticated": ok, "reason": ""}
		if !ok {
			out["data"].(map[string]any)["reason"] = "token 不匹配"
		}
	case "CurrentModelRequest":
		out["data"] = map[string]any{
			"modelLoaded": true, "modelName": s.ModelName, "modelID": "model-1",
			"numberOfLive2DParameters": 42, "numberOfLive2DArtmeshes": 12,
		}
	case "InjectParameterDataRequest":
		inj := Injection{FaceFound: true, Mode: "set", Weight: 1, Values: map[string]float64{}}
		if v, ok := d["faceFound"].(bool); ok {
			inj.FaceFound = v
		}
		if v, ok := d["mode"].(string); ok {
			inj.Mode = v
		}
		if v, ok := d["weight"].(float64); ok {
			inj.Weight = v
		}
		if arr, ok := d["parameterValues"].([]any); ok {
			for _, it := range arr {
				if m, ok := it.(map[string]any); ok {
					id, _ := m["id"].(string)
					if val, ok := m["value"].(float64); ok {
						inj.Values[id] = val
					}
				}
			}
		}
		s.mu.Lock()
		s.injections = append(s.injections, inj)
		s.mu.Unlock()
		out["data"] = map[string]any{}
	case "ExpressionStateRequest":
		s.mu.Lock()
		list := make([]any, 0, len(s.expressions))
		for _, e := range s.expressions {
			list = append(list, e)
		}
		s.mu.Unlock()
		out["data"] = map[string]any{"expressions": list}
	case "HotkeysInCurrentModelRequest":
		s.mu.Lock()
		list := make([]any, 0, len(s.hotkeys))
		for _, h := range s.hotkeys {
			list = append(list, h)
		}
		s.mu.Unlock()
		out["data"] = map[string]any{"availableHotkeys": list}
	case "ExpressionActivationRequest", "HotkeyTriggerRequest":
		out["data"] = map[string]any{}
	default:
		out["data"] = map[string]any{}
	}
	return out
}

// WaitForInjections 等待至少 n 次注入（最多 wait 时长）。
func (s *Server) WaitForInjections(n int, wait time.Duration) bool {
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		if len(s.Injections()) >= n {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}
