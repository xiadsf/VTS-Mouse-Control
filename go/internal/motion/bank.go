// Package motion 是待机动作与情绪引擎，逐行移植自 main.py 第八节「待机动作引擎」
// （第 1479-1995 行）与第七节「AIRI MAGIC 曲线库」（MotionBank / sample）。
//
// 移植清单（Python 符号 → Go 符号）：
//
//	HEAD_AXES                 → headAxis（由 params.HeadAxes 构建，不另写字面量）
//	curve_head_pose           → CurveHeadPose
//	curve_face_pose           → CurveFacePose
//	curve_to_pose             → CurveToPose
//	cubism_ease               → CubismEase
//	cubism_fade_weight        → CubismFadeWeight
//	blink_env                 → BlinkEnv
//	gesture_pose              → GesturePose
//	class MotionBank          → Bank / LoadBank / (*Bank).Sample
//	clamp                     → clampF
//	airi_saccade_interval     → airiSaccadeInterval
//	random_interval           → randomInterval
//	class IdleEngine          → IdleEngine / NewIdleEngine / NewIdleEngineSeeded
//	IdleEngine._pick          → (*IdleEngine).pick
//	IdleEngine._start         → (*IdleEngine).start
//	IdleEngine._sample_curve  → (*IdleEngine).sampleCurve
//	IdleEngine._release_emotion → (*IdleEngine).releaseEmotion
//	IdleEngine.pop_emotion_events → (*IdleEngine).PopEmotionEvents
//	IdleEngine.update         → (*IdleEngine).Update
//	IdleEngine.last_layers    → (*IdleEngine).LastLayers
//	STATE.pending_preview / pop_preview → (*IdleEngine).PushPreview / popPreview
//	STATE.log                 → (*IdleEngine).Logf
//
// 动作池与情绪目录来自 internal/catalog；曲线数据（airi_motions.json /
// airi_motions_var.json）来源：Project AIRI (https://github.com/moeru-ai/airi)，
// Copyright (c) 2024-PRESENT Neko Ayaka / Moeru AI Project AIRI Team (MIT)。
package motion

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
)

// 内嵌的曲线文件与 main.py 的载入清单逐字对应：
//
//	MOTION_FILE = os.path.join(BASE_DIR, "airi_motions.json")
//	MotionBank.__init__ 再追加 BASE_DIR/airi_motions_var.json（0.2.2 的 VAR 扩样）
//
// 核对结论：airi_motions.json 的顶层键只有 _attribution / idle-calm /
// speaking-excited；var-calm-01..03、var-excited-01..06 这六条只存在于
// airi_motions_var.json，而 catalog 里的 airi-var-clip 会随机引用它们。
// 所以 MOTION_FILE 虽然只指向第一个文件，运行时仍旧会读第二个 —— 两个文件都内嵌。
//
//go:embed airi_motions.json airi_motions_var.json
var curveFS embed.FS

// curveFiles 是载入顺序（与 Python 的 files 列表一致）。顺序决定 Profiles() 的
// 返回次序，也是 Bank 内部保持的插入序。
var curveFiles = []string{"airi_motions.json", "airi_motions_var.json"}

// CurveProfile 是一条 MAGIC 曲线，对应 Python 里 self.data[profile] 那个 dict。
// 字段名与 JSON 键完全一致（stepMs 是毫秒/帧，sourceDurationMs 只用于日志）。
type CurveProfile struct {
	Fields           []string    `json:"fields"`
	Frames           [][]float64 `json:"frames"`
	StepMs           float64     `json:"stepMs"`
	SourceDurationMs float64     `json:"sourceDurationMs"`
}

// Bank 是 AIRI MAGIC 曲线库（对应 Python 的 class MotionBank）。
//
// 与 Python 的 dict 一样保留插入顺序（chunk 内按 JSON 键序），因此 Profiles()
// 的返回顺序稳定：先 idle-calm / speaking-excited，再 var-*。
type Bank struct {
	profiles map[string]*CurveProfile
	order    []string
}

// LoadBank 解析内嵌的曲线数据（对应 MotionBank(MOTION_FILE) 的构造过程）。
//
// Python 侧单个文件读取失败只记录日志并继续（剩余曲线仍可用），这里保持一致：
// 只有一条曲线都没载入时才返回错误；返回的 Bank 始终非 nil，空库也能安全调用
// Sample / Profiles。
func LoadBank() (*Bank, error) {
	b := &Bank{profiles: make(map[string]*CurveProfile, 8)}
	var firstErr error
	for _, name := range curveFiles {
		raw, err := curveFS.ReadFile(name)
		if err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("motion: 读取内嵌曲线 %s 失败: %w", name, err)
			}
			continue
		}
		if err := b.merge(name, raw); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if len(b.order) == 0 {
		if firstErr == nil {
			firstErr = errors.New("motion: 内嵌曲线里没有任何可用档位")
		}
		return b, firstErr
	}
	return b, nil
}

// merge 把一个曲线文件的顶层对象并入 Bank。
//
// 用 json.Decoder 逐个键读取而不是先解到 map，是为了保住 JSON 的键顺序
// （Python dict 保序，Profiles() 依赖这个顺序）。
func (b *Bank) merge(name string, raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return fmt.Errorf("motion: %s 解析失败: %w", name, err)
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return fmt.Errorf("motion: %s 顶层不是 JSON 对象", name)
	}
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return fmt.Errorf("motion: %s 读取键失败: %w", name, err)
		}
		key, _ := keyTok.(string)
		var rawVal json.RawMessage
		if err := dec.Decode(&rawVal); err != nil {
			return fmt.Errorf("motion: %s 读取 %q 失败: %w", name, key, err)
		}
		// 与 Python 一致：跳过 "_attribution" 这类说明键。
		if strings.HasPrefix(key, "_") {
			continue
		}
		var p CurveProfile
		if err := json.Unmarshal(rawVal, &p); err != nil {
			continue // 不是对象 / 结构不符：Python 的 isinstance 检查同样跳过
		}
		if len(p.Frames) == 0 {
			continue // Python: "frames" not in v → 跳过
		}
		if _, dup := b.profiles[key]; !dup {
			b.order = append(b.order, key) // 同名后写覆盖值，但保持首次插入位置（同 Python dict）
		}
		b.profiles[key] = &p
	}
	if _, err := dec.Token(); err != nil { // 收尾的 '}'
		return fmt.Errorf("motion: %s 结尾不完整: %w", name, err)
	}
	return nil
}

// Profiles 返回可用曲线档位名（插入序）。
func (b *Bank) Profiles() []string {
	if b == nil || len(b.order) == 0 {
		return nil
	}
	out := make([]string, len(b.order))
	copy(out, b.order)
	return out
}

// profile 取档位（内部用，nil 安全）。
func (b *Bank) profile(name string) *CurveProfile {
	if b == nil {
		return nil
	}
	return b.profiles[name]
}

// TotalMs 返回曲线一圈的总时长（len(frames) * stepMs），缺档位时为 0。
// 对应 Python _sample_curve 里的 total = len(d["frames"]) * float(d.get("stepMs", 50))。
func (b *Bank) TotalMs(name string) float64 {
	p := b.profile(name)
	if p == nil || len(p.Frames) == 0 {
		return 0
	}
	step := p.StepMs
	if step <= 0 {
		step = 50
	}
	return float64(len(p.Frames)) * step
}

// Sample 在 t_ms 处对曲线做线性插值（对应 MotionBank.sample）。
//
// 关键细节（与 Python 逐行一致）：
//   - 按 total 取模循环，t_ms 为负时 Python 的 % 结果仍非负 → pyMod 复刻；
//   - i = floor(t / step)，a = frames[i % n]，b = frames[(i+1) % n]，
//     返回 {field: a[j] + (b[j]-a[j]) * w}，w = (t - i*step) / step。
//
// 每次返回新 map：segment 模式的交叉淡化会就地写这份结果，不能复用缓存。
func (b *Bank) Sample(name string, tMs float64) map[string]float64 {
	p := b.profile(name)
	if p == nil || len(p.Frames) == 0 {
		return nil
	}
	step := p.StepMs
	if step <= 0 {
		step = 50 // 数据里恒为 50；Python 的 d["stepMs"] 缺键会抛异常，这里取安全默认
	}
	total := float64(len(p.Frames)) * step
	t := pyMod(tMs, total)
	i := int(t / step)
	if i < 0 {
		i = 0
	}
	n := len(p.Frames)
	a := p.Frames[i%n]
	bb := p.Frames[(i+1)%n]
	w := (t - float64(i)*step) / step
	out := make(map[string]float64, len(p.Fields))
	for j, k := range p.Fields {
		if j >= len(a) || j >= len(bb) {
			continue // 数据异常时跳过该字段（Python 会 IndexError，这里选择不崩）
		}
		out[k] = a[j] + (bb[j]-a[j])*w
	}
	return out
}

// pyMod 复刻 Python 的浮点取模：结果与除数同号（恒非负），Go 的 math.Mod 会保留负号。
func pyMod(v, m float64) float64 {
	if m <= 0 {
		return 0
	}
	r := math.Mod(v, m)
	if r < 0 {
		r += m
	}
	return r
}
