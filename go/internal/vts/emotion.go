package vts

import (
	"context"
	"errors"
	"fmt"

	"vtsmc/internal/config"
)

// ApplyEmotion 按 emotion.channel 触发 / 释放一个情绪，逐行对应 Python 的
// VTSClient.apply_emotion()（main.py 2198-2218）。返回 (ok, 说明)：
// 成功时说明是 channel 名（"expression" / "hotkey"），失败时是原因。
//
// 与 Python 一致的三条分支：
//   - expression：直接激活 / 关闭 .exp3.json，不需要热键；
//   - hotkey：热键名先用当前模型的整张热键表换成 hotkeyID，再触发；
//   - 其它（含 params）：不发 VTS 请求，由引擎用参数近似模拟。
func (c *Client) ApplyEmotion(cfg config.Config, aid string, on bool) (ok bool, why string) {
	target := cfg.Emotion.ExpressionMap[aid]
	if target == "" {
		// Python: target = (em.get("expression_map") or {}).get(aid) or ""
		//         if not target: return (False, "未配置映射")
		return false, "未配置映射"
	}
	channel := cfg.Emotion.Channel
	if channel == "" {
		channel = "params" // Python: em.get("channel", "params")
	}

	var (
		resp map[string]any
		err  error
	)
	switch channel {
	case "expression":
		// Python set_expression：data.active + data.expressionFile（实测 camelCase）。
		resp, err = c.SetExpression(on, target)
	case "hotkey":
		// Python _resolve_hotkey：热键名先查表换成 hotkeyID，再把 ID 原样发回去。
		resp, err = c.TriggerHotkey(c.resolveHotkey(target))
	default:
		// 参数近似通道由引擎自己算参数，不走 VTS 请求（Python: return (False, "channel=params")）。
		return false, "channel=params"
	}
	if err != nil {
		// Python: return (False, "%s: %s" % (type(e).__name__, e))
		return false, errorWhy(err)
	}
	if e := dataField(resp, "errorID"); isTruthy(e) {
		// Python: "errorID %s（%s）" % (err, (resp or {}).get("message", ""))
		return false, fmt.Sprintf("errorID %v（%s）", e, errorMessage(resp))
	}
	return true, channel
}

// resolveHotkey 对应 Python 的 _resolve_hotkey()：热键名 → hotkeyID。
// 首次调用时缓存当前模型的整张表（名字和 ID 都映射到自己），之后不再请求；
// 查不到就原样返回（VTS 也接受直接传 hotkeyID）。
func (c *Client) resolveHotkey(nameOrID string) string {
	c.hkMu.Lock()
	defer c.hkMu.Unlock()
	if len(c.hotkeyCache) == 0 {
		// 失败时保持空表，下次调用会重试（与 Python 的 except 分支一致）。
		r, err := c.ListHotkeys()
		if err != nil {
			c.logf("读取热键列表失败：" + err.Error())
		} else if raw, ok := dataField(r, "availableHotkeys").([]any); ok {
			for _, item := range raw {
				h, ok := item.(map[string]any)
				if !ok {
					continue
				}
				hid := asString(h["hotkeyID"])
				if name := asString(h["name"]); name != "" {
					c.hotkeyCache[name] = hid
				}
				if hid != "" {
					c.hotkeyCache[hid] = hid
				}
			}
		}
	}
	if v := c.hotkeyCache[nameOrID]; v != "" {
		return v
	}
	return nameOrID
}

// errorMessage 对应 Python 的 (resp or {}).get("message", "")。
func errorMessage(resp map[string]any) string {
	if resp == nil {
		return ""
	}
	v, ok := resp["message"]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

// errorWhy 对应 Python 的 "%s: %s" % (type(e).__name__, e)。
// Go 没有 Python 的异常类名，这里按错误类型给出等价前缀，界面文案保持同样的形状。
func errorWhy(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "TimeoutError: " + err.Error()
	case errors.Is(err, context.Canceled):
		return "CancelledError: " + err.Error()
	case errors.Is(err, ErrClosed), errors.Is(err, ErrNotConnected):
		return "ConnectionClosedError: " + err.Error()
	default:
		return "Error: " + err.Error()
	}
}
