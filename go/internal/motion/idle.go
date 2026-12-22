package motion

import (
	"fmt"
	"math"
	rand "math/rand/v2"
	"sync"

	"vtsmc/internal/catalog"
	"vtsmc/internal/config"
)

// EmotionEvent 是一个待发送的原生表情 / 热键事件，对应 Python emotion_events 里的
// (emotion_id, active) 二元组。
//
// 0.3.0（T3）原文：IdleEngine 在引擎线程同步执行，不能直接 await，所以只排队事件，
// 由 engine_loop 取走并发送（先取后清，避免重发）。
type EmotionEvent struct {
	ID string
	On bool
}

// randSource 是引擎用到的全部随机能力（Python 侧对应 random 模块的
// random / uniform / choice / choices，它们底层都只消耗一个 [0,1) 浮点）。
// 抽成接口是为了测试能注入固定序列，与 Python 参考实现逐帧对齐。
type randSource interface {
	Float64() float64
}

// randUniform 等价 Python random.uniform(a, b) = a + (b-a)*random()。
func randUniform(r randSource, lo, hi float64) float64 { return lo + (hi-lo)*r.Float64() }

// pickIndex 等价 Python random.choice 的均匀取位（seq[int(random()*len(seq))]）。
// 注：CPython 的 random.choice 内部走 _randbelow/getrandbits，无法用同一个浮点数复现；
// 这里与 Python 的分布同为均匀，且刻意只消耗一个 Float64，便于测试对齐调用顺序。
func pickIndex(r randSource, n int) int {
	if n <= 0 {
		return 0
	}
	i := int(r.Float64() * float64(n))
	if i < 0 {
		i = 0
	}
	if i >= n {
		i = n - 1
	}
	return i
}

// weightedIndex 等价 Python random.choices(pool, weights=w, k=1)[0]：
// r = random() * sum(w)，按累积权重取第一个 cum >= r 的位置。
func weightedIndex(r randSource, weights []float64) int {
	total := 0.0
	for _, w := range weights {
		total += w
	}
	x := r.Float64() * total
	acc := 0.0
	for i, w := range weights {
		acc += w
		if acc >= x {
			return i
		}
	}
	return len(weights) - 1
}

// airiSaccadeP 是 AIRI utils/eye-motions.ts 的扫视间隔概率表（main.py 第 1192 行）。
// AIRI 用非均匀分布生成扫视间隔，比 uniform(400,2200) 更拟人。
var airiSaccadeP = []float64{0.075, 0.11, 0.125, 0.14, 0.125, 0.05, 0.04, 0.03, 0.02, 1.0}

// airiSaccadeCum 是概率表的累积和（对应 main.py 里用循环算出的 AIRI_SACCADE_CUM）。
var airiSaccadeCum = func() []float64 {
	out := make([]float64, 0, len(airiSaccadeP))
	t := 0.0
	for _, p := range airiSaccadeP {
		t += p
		out = append(out, t)
	}
	return out
}()

// airiSaccadeInterval 复刻 AIRI randomSaccadeInterval() 的概率形状，
// 区间映射到用户配置的 [min,max]（main.py 的 airi_saccade_interval）。
//
// 注意 step 用 len(cum)（=10）而不是 len-1，且最后一项 cum 是 1.715 —— 这两点都是
// 原实现的既有行为，不能「修正」，否则间隔分布与 Python 不一致。
func airiSaccadeInterval(r randSource, minMs, maxMs float64) float64 {
	hi := math.Max(minMs+1.0, maxMs)
	step := (hi - minMs) / float64(len(airiSaccadeCum))
	x := r.Float64()
	for i, cum := range airiSaccadeCum {
		if x <= cum {
			return minMs + (float64(i)+r.Float64())*step
		}
	}
	return minMs + (float64(len(airiSaccadeCum)-1)+r.Float64())*step
}

// randomInterval 对应 main.py 的 random_interval。
func randomInterval(r randSource, minMs, maxMs float64, mode string) float64 {
	if mode == "uniform" {
		return randUniform(r, minMs, math.Max(minMs, maxMs))
	}
	return airiSaccadeInterval(r, minMs, maxMs)
}

// activeGesture 对应 Python self.active 那个 dict（{id, t_ms, dur, offset,
// profile, preview, native}）。layer 是 ACTION_BY_ID[id]["layer"] 的缓存，
// 原实现每次交叉淡化过滤时都重新查表，结果与缓存完全相同。
type activeGesture struct {
	id      string
	tMs     float64
	dur     float64
	offset  float64
	profile string
	preview bool
	native  bool
	layer   string
}

// fadingGesture 对应 Python self.fading 里的 (gesture, left_ms, total_ms) 三元组。
type fadingGesture struct {
	g     *activeGesture
	left  float64
	total float64
}

// curveSegment 对应 Python self.curve_prev 的 (offset, elapsed) 元组。
type curveSegment struct {
	offset  float64
	elapsed float64
}

// IdleEngine 是待机动作引擎（对应 main.py 的 class IdleEngine）。
//
// 底盘层（呼吸 / MAGIC 曲线 / 眨眼 / 随机动作）始终播放，鼠标跟随叠加在其之上。
// 除 PushPreview / PopEmotionEvents 之外，所有方法都只在引擎线程调用 —— 与原实现
// 一致（Python 里 IdleEngine 也跑在 engine_loop 的 asyncio 任务里，靠 GIL 串行）。
type IdleEngine struct {
	bank *Bank
	rng  randSource

	curveT float64

	active *activeGesture
	fading []fadingGesture

	nextGestureMs float64
	lastAction    string
	seq           int

	blinkCountdown float64
	blinkElapsed   float64 // <0 表示当前没有眨眼在进行
	blinkDouble    bool
	blinkDur       float64

	currentActionName string

	// last_layers：各层对头部角的瞬时贡献（绝对值峰值），供 --scope 观察。
	lastLayers map[string]float64

	emotionEvents []EmotionEvent // [(emotion_id, active)]

	// ActiveEmotion 是当前由原生表情 / 热键通道播放的情绪 id（空 = 没有）。
	// engine_loop 在退出时会读取它补发一次 active=false。
	ActiveEmotion string
	// EmotionNativeOK 一次原生表情失败后由 engine_loop 置 false，回落到参数近似。
	EmotionNativeOK bool

	curveOffset  float64
	curveElapsed float64
	curveSegLen  float64
	curvePrev    *curveSegment

	// 待播的「试播」动作（对应 STATE.pending_preview：单槽位、后写覆盖）。
	// 界面线程会写它，所以单独加锁。
	previewMu      sync.Mutex
	pendingPreview string

	// Logf 非空时接收与 Python STATE.log 等价的运行日志（「待机动作：…」/「试播：…」）。
	Logf func(string)
}

// NewIdleEngine 用系统随机源构造引擎（对应 Python IdleEngine(bank)）。
func NewIdleEngine(b *Bank) *IdleEngine {
	return newIdleEngine(b, rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
}

// NewIdleEngineSeeded 用固定种子构造引擎，供测试复现同一串随机行为。
func NewIdleEngineSeeded(b *Bank, seed uint64) *IdleEngine {
	// 两路 PCG 状态都从 seed 派生（spread 常数取 PCG 参考实现的乘子），
	// 同一个 seed 必然得到同一条序列。
	src := rand.New(rand.NewPCG(seed, seed*6364136223846793005+1442695040888963407))
	return newIdleEngine(b, src)
}

// newIdleEngine 是真正的构造器（Python __init__ 的字段初始化逐条对应）。
func newIdleEngine(b *Bank, src randSource) *IdleEngine {
	return &IdleEngine{
		bank:              b,
		rng:               src,
		nextGestureMs:     2500.0,
		blinkCountdown:    3000.0,
		blinkElapsed:      -1.0,
		currentActionName: "—",
		lastLayers:        map[string]float64{"curve": 0, "gesture": 0, "breath": 0, "blink": 0},
		EmotionNativeOK:   true,
	}
}

// PushPreview 入队一个「试播」动作（对应 gui.py 里的 E.STATE.pending_preview = aid）。
//
// Python 的 pending_preview 是单槽位、后写覆盖；这里保持一致。界面线程可调用。
func (ie *IdleEngine) PushPreview(aid string) {
	ie.previewMu.Lock()
	ie.pendingPreview = aid
	ie.previewMu.Unlock()
}

// popPreview 取走待播动作（对应 STATE.pop_preview）。
func (ie *IdleEngine) popPreview() string {
	ie.previewMu.Lock()
	p := ie.pendingPreview
	ie.pendingPreview = ""
	ie.previewMu.Unlock()
	return p
}

func (ie *IdleEngine) logf(format string, args ...any) {
	if ie.Logf != nil {
		ie.Logf(fmt.Sprintf(format, args...))
	}
}

// PopEmotionEvents 取走待发送的情绪事件（对应 pop_emotion_events：先取后清）。
func (ie *IdleEngine) PopEmotionEvents() []EmotionEvent {
	if len(ie.emotionEvents) == 0 {
		return nil
	}
	out := ie.emotionEvents
	ie.emotionEvents = nil
	return out
}

// LastLayers 返回上一帧的分层头部贡献（curve/gesture/breath/blink）。
//
// 返回副本：build_pose 会往上写 beat / follow 两项（Python 里对应
// `layers = dict(idle_engine.last_layers)` 的那次拷贝），不能污染引擎内部状态。
func (ie *IdleEngine) LastLayers() map[string]float64 {
	out := make(map[string]float64, 4)
	if ie == nil || ie.lastLayers == nil {
		return out
	}
	for k, v := range ie.lastLayers {
		out[k] = v
	}
	return out
}

// pick 从动作池里挑一个动作（对应 IdleEngine._pick）。
//
// 过滤顺序与原实现一致：
//  1. 动作配置 enabled（缺省 True）、weight > 0（缺省 1）、allow_repeat 关闭时排除上一个动作；
//  2. 池子空了就退回「只要 enabled」；
//  3. pick_mode：sequence 按 seq 轮转（不消耗随机数）、uniform 均匀、其余按权重。
func (ie *IdleEngine) pick(cfg config.Config) *catalog.Action {
	acts := cfg.Idle.Actions
	pool := make([]catalog.Action, 0, len(catalog.All))
	for _, a := range catalog.All {
		ac, has := acts[a.ID]
		enabled, weight := true, 1.0
		if has {
			enabled, weight = ac.Enabled, ac.Weight
		}
		if !enabled || weight <= 0 {
			continue
		}
		if !cfg.Idle.AllowRepeat && a.ID == ie.lastAction {
			continue
		}
		pool = append(pool, a)
	}
	if len(pool) == 0 {
		// 兜底：只按 enabled 过滤（Python 的第二个 pool 推导，不再看权重）
		for _, a := range catalog.All {
			if ac, has := acts[a.ID]; !has || ac.Enabled {
				pool = append(pool, a)
			}
		}
	}
	if len(pool) == 0 {
		return nil
	}
	switch cfg.Idle.PickMode {
	case "sequence":
		a := &pool[ie.seq%len(pool)]
		ie.seq++
		return a
	case "uniform":
		return &pool[pickIndex(ie.rng, len(pool))]
	}
	weights := make([]float64, len(pool))
	for i, a := range pool {
		w := 1.0
		if ac, has := acts[a.ID]; has {
			w = ac.Weight
		}
		weights[i] = w
	}
	return &pool[weightedIndex(ie.rng, weights)]
}

// start 开始播放一个动作（对应 IdleEngine._start）。
func (ie *IdleEngine) start(aid string, cfg config.Config, preview bool) {
	meta, ok := catalog.ByID[aid]
	if !ok {
		return
	}
	dur := float64(meta.DurationMs)
	if ac, has := cfg.Idle.Actions[aid]; has && ac.DurationMs > 0 {
		// Python: float(ac.get("duration_ms", meta["duration_ms"]))。
		// Go 的 ActionCfg 是值类型，无法区分「键缺失」与「显式 0」；
		// 显式 0 在 sanitize 里本来就会被夹到 100，所以这里把 0 当作缺省用元数据时长。
		dur = float64(ac.DurationMs)
	}
	// 0.3.0（T3）：情绪是否走模型原生通道 —— 必须逐动作判断，
	// 映射表里没配的那个动作要回落到参数近似，不能整体关闭。
	em := cfg.Emotion
	native := meta.Tag == "expression" &&
		em.Channel != "params" &&
		ie.EmotionNativeOK &&
		em.ExpressionMap[aid] != ""
	if ie.ActiveEmotion != "" && (ie.ActiveEmotion != aid || native) {
		ie.releaseEmotion(cfg)
	}
	if native {
		ie.emotionEvents = append(ie.emotionEvents, EmotionEvent{ID: aid, On: true})
		ie.ActiveEmotion = aid
	}
	layer := meta.Layer
	if layer == "" {
		layer = "body"
	}
	if ie.active != nil && cfg.Idle.CrossfadeMs > 0 {
		ie.fading = append(ie.fading, fadingGesture{
			g:     ie.active,
			left:  float64(cfg.Idle.CrossfadeMs),
			total: float64(cfg.Idle.CrossfadeMs),
		})
	}
	// 0.3.2（T5）：同层互斥 + 数量上限。
	// 同层旧动作直接丢弃（眨眼叠眨眼只会变糊），跨层仍可叠加（眨眼 + 身体 + 情绪）。
	// 过滤发生在「刚推进去的旧动作」之后 —— 与 Python 列表推导的顺序一致，
	// 因此同层切换根本不会产生交叉淡化。
	kept := make([]fadingGesture, 0, len(ie.fading))
	for _, f := range ie.fading {
		if f.g.layer == layer {
			continue
		}
		kept = append(kept, f)
	}
	ie.fading = kept
	if maxf := cfg.Idle.MaxFading; len(ie.fading) > maxf {
		if maxf > 0 {
			ie.fading = ie.fading[len(ie.fading)-maxf:]
		} else {
			ie.fading = nil
		}
	}
	offset := 0.0
	if meta.Kind == "curve" {
		offset = randUniform(ie.rng, 0, 50000)
	}
	prof := meta.Profile
	if len(meta.ProfilePool) > 0 {
		prof = meta.ProfilePool[pickIndex(ie.rng, len(meta.ProfilePool))]
	}
	ie.active = &activeGesture{
		id: aid, tMs: 0, dur: dur, offset: offset, profile: prof,
		preview: preview, native: native, layer: layer,
	}
	ie.lastAction = aid
	ie.currentActionName = meta.Name
	kind := "待机动作"
	if preview {
		kind = "试播"
	}
	ie.logf("%s：%s", kind, meta.Name)
}

// sampleCurve 是常驻曲线采样（对应 IdleEngine._sample_curve）。
//
// loop（默认）：curve_t 线性推进，MotionBank 内部按 total 取模 —— 与 0.2.9 一致。
// segment（0.3.1 · T4）：每次随机播 8–20 秒（可配），段间用 crossfade_ms 交叉淡化，
// 避免「每 64.5 秒一模一样地循环一次」。
func (ie *IdleEngine) sampleCurve(cfg config.Config, dtMs float64) map[string]float64 {
	idle := cfg.Idle
	prof := idle.Profile
	if idle.CurveLoopMode != "segment" {
		return ie.bank.Sample(prof, ie.curveT)
	}
	total := ie.bank.TotalMs(prof)
	if total <= 0 {
		return nil
	}
	lo := float64(idle.CurveSegmentMinMs)
	hi := float64(idle.CurveSegmentMaxMs)
	// Python 的 .get(key, 默认值) 语义：这些是可选段长，零值按缺省处理。
	// （sanitize 后真实配置恒 >= 1000，因此不影响线上行为。）
	if lo <= 0 {
		lo = 8000
	}
	if hi <= 0 {
		hi = 20000
	}
	if hi < lo {
		hi = lo
	}
	if ie.curveSegLen <= 0.0 {
		ie.curveSegLen = randUniform(ie.rng, lo, hi)
		ie.curveOffset = randUniform(ie.rng, 0.0, math.Max(1.0, total-1000.0))
		ie.curveElapsed = 0.0
	}
	ie.curveElapsed += dtMs * idle.CurveSpeed
	if ie.curveElapsed >= ie.curveSegLen {
		// 换段：保留上一段的时间轴，供交叉淡化使用
		ie.curvePrev = &curveSegment{offset: ie.curveOffset, elapsed: ie.curveElapsed}
		ie.curveSegLen = randUniform(ie.rng, lo, hi)
		ie.curveOffset = randUniform(ie.rng, 0.0, math.Max(1.0, total-1000.0))
		ie.curveElapsed = 0.0
	}
	cur := ie.bank.Sample(prof, ie.curveOffset+ie.curveElapsed)
	if ie.curvePrev != nil && cur != nil {
		off, elapsed := ie.curvePrev.offset, ie.curvePrev.elapsed
		fade := math.Max(1.0, float64(idle.CrossfadeMs))
		if ie.curveElapsed < fade {
			w := CubismEase(ie.curveElapsed / fade)
			old := ie.bank.Sample(prof, off+elapsed+ie.curveElapsed)
			if old != nil {
				for k := range cur {
					if ov, ok := old[k]; ok {
						cur[k] = ov*(1.0-w) + cur[k]*w
					}
				}
			}
		} else {
			ie.curvePrev = nil
		}
	}
	return cur
}

// releaseEmotion 释放当前原生情绪（对应 _release_emotion：发 active=false /
// 再次触发热键）。
func (ie *IdleEngine) releaseEmotion(cfg config.Config) {
	if ie.ActiveEmotion == "" {
		return
	}
	// Python: bool(cfg.get("emotion", {}).get("release_on_end", True))。
	// Go 的 bool 字段无法表达「未填」，以结构体值为准（默认配置里是 true）。
	if cfg.Emotion.ReleaseOnEnd {
		ie.emotionEvents = append(ie.emotionEvents, EmotionEvent{ID: ie.ActiveEmotion, On: false})
	}
	ie.ActiveEmotion = ""
}

// Update 推进一帧（对应 IdleEngine.update）。
//
// 底盘层：随机动作始终播放，鼠标跟随叠加在其之上。
// moving=true 时按 blend.curve_while_follow / action_while_follow 略微收敛幅度，
// 但**不会停止**动作；呼吸与眨眼始终满强度。
// fw：跟随层当前强度（follow_w × blend.follow_gain，0~1）。
//
// 0.2.9（R1）：头部角与其余分量分开累计。跟随时头部乘
// (1 - idle.curve_follow_suppress × fw)，把「看向哪里」的主导权让给鼠标；
// 嘴、眼开合、身体、位移分量保持原样，模型不会因为被跟随而失去表情与身体律动。
//
// 返回 (pose 增量 dict, 当前动作名)。
func (ie *IdleEngine) Update(dtMs float64, moving bool, cfg config.Config, fw float64) (map[string]float64, string) {
	idle := cfg.Idle
	m := cfg.Motion
	b := cfg.Blend
	curveGain, actionGain := 1.0, 1.0
	if moving {
		curveGain = b.CurveWhileFollow
		actionGain = b.ActionWhileFollow
	}
	deltas := make(map[string]float64, 12)
	headD := make(map[string]float64, len(headAxis))
	lay := map[string]float64{"curve": 0, "gesture": 0, "breath": 0, "blink": 0}
	add := func(k string, v float64) { deltas[k] += v }
	addHead := func(k string, v float64, layer string) {
		headD[k] += v
		// 0.2.11（T2）：只统计头部角（脸朝向），取每层当帧绝对值峰值
		if layer != "" && headAxis[k] && math.Abs(v) > lay[layer] {
			lay[layer] = math.Abs(v)
		}
	}

	// --- 1) 常驻呼吸层（AIRI CubismBreath）---
	ie.curveT += dtMs * idle.CurveSpeed
	phase := 2 * math.Pi * (ie.curveT / 1000.0) / math.Max(0.5, m.BreathPeriod)
	bv := math.Sin(phase)
	addHead("FaceAngleY", bv*m.BreathAmp*0.5, "breath")
	add("BodyAngleY", bv*m.BreathAmp*0.22)
	add("FacePositionY", bv*m.BreathAmp*0.06)
	addHead("FaceAngleZ", math.Sin(phase*0.5)*0.55, "breath")

	// --- 2) AIRI MAGIC 待机曲线（头 / 非头分开累计，0.2.9）---
	if frame := ie.sampleCurve(cfg, dtMs); frame != nil {
		strength := idle.CurveStrength * curveGain
		for k, v := range CurveHeadPose(frame, cfg) {
			addHead(k, v*strength, "curve")
		}
		for k, v := range CurveFacePose(frame, cfg) {
			add(k, v*strength)
		}
	}

	// --- 3) 眨眼（常驻，独立于动作池）---
	if m.BlinkEnabled {
		ie.blinkCountdown -= dtMs
		if ie.blinkCountdown <= 0 && ie.blinkElapsed < 0 {
			ie.blinkElapsed = 0.0
			ie.blinkDouble = ie.rng.Float64() < m.DoubleBlinkChance
			dur := float64(m.BlinkDurationMs)
			if ie.blinkDouble {
				dur *= 1.9
			}
			ie.blinkDur = dur
			ie.blinkCountdown = randUniform(ie.rng, float64(m.BlinkMinMs), float64(m.BlinkMaxMs))
		}
		if ie.blinkElapsed >= 0 {
			ie.blinkElapsed += dtMs
			t := ie.blinkElapsed / math.Max(1.0, ie.blinkDur)
			c := BlinkEnv(t, ie.blinkDouble)
			add("EyeOpenLeft", -m.EyeOpenNeutral*c)
			add("EyeOpenRight", -m.EyeOpenNeutral*c)
			if v := m.EyeOpenNeutral * c; v > lay["blink"] {
				lay["blink"] = v
			}
			if t >= 1.0 {
				ie.blinkElapsed = -1.0
			}
		}
	}

	// --- 4) 随机动作调度（计时器常驻，动作始终播放）---
	if preview := ie.popPreview(); preview != "" {
		ie.start(preview, cfg, true)
	}
	ie.nextGestureMs -= dtMs
	if idle.Enabled && ie.nextGestureMs <= 0 {
		if a := ie.pick(cfg); a != nil {
			ie.start(a.ID, cfg, false)
		}
		lo := float64(idle.GestureMinMs)
		hi := math.Max(lo, float64(idle.GestureMaxMs))
		ie.nextGestureMs = randomInterval(ie.rng, lo, hi, idle.IntervalMode)
	}

	// --- 5) 动作姿态 × AIRI/Cubism fadeWeight ---
	// 复刻 ACubismMotion.updateParameters：fadeWeight = weight * fadeIn * fadeOut，
	// fadeOut 在结束前 action_fade_ms 就开始，动作结束时权重已为 0，不再硬切。
	actionFade := float64(idle.ActionFadeMs)
	if g := ie.active; g != nil {
		g.tMs += dtMs
		t := g.tMs / math.Max(1.0, g.dur)
		gain := actionGain
		if g.preview {
			gain = 1.0
		}
		if t >= 1.0 {
			ie.active = nil
			ie.currentActionName = "—"
			ie.releaseEmotion(cfg)
		} else {
			w := CubismFadeWeight(g.tMs, g.dur, actionFade) * gain
			for k, v := range GesturePose(g.id, t, cfg, ie.bank, g.offset, g.profile, g.native) {
				if headAxis[k] {
					addHead(k, v*w, "gesture")
				} else {
					add(k, v*w)
				}
			}
		}
	}
	stillFading := make([]fadingGesture, 0, len(ie.fading))
	for _, f := range ie.fading {
		left := f.left - dtMs
		if left <= 0 {
			continue
		}
		g := f.g
		g.tMs += dtMs
		t := g.tMs / math.Max(1.0, g.dur)
		if t >= 1.0 {
			continue
		}
		// 交叉淡化也用 easeSine（旧实现是线性，端点导数不为 0 → 折角）
		wCross := CubismEase(left / f.total)
		wOwn := CubismFadeWeight(g.tMs, g.dur, actionFade)
		gain := actionGain
		if g.preview {
			gain = 1.0
		}
		for k, v := range GesturePose(g.id, t, cfg, ie.bank, g.offset, g.profile, g.native) {
			if headAxis[k] {
				addHead(k, v*wCross*wOwn*gain, "gesture")
			} else {
				add(k, v*wCross*wOwn*gain)
			}
		}
		stillFading = append(stillFading, fadingGesture{g: g, left: left, total: f.total})
	}
	ie.fading = stillFading

	// 0.2.9（R1）：头部让权。fw 已含 blend.follow_gain，
	// 所以把「跟随强度」调小的时候让权也同步变小 —— 不会出现
	// 「跟得越弱反而越僵」的反直觉行为。
	sup := clampF(idle.CurveFollowSuppress, 0.0, 1.0)
	keep := 1.0 - sup*clampF(fw, 0.0, 1.0)
	for k, v := range headD {
		deltas[k] += v * keep
	}
	// --scope 里看到的应是「实际生效」的头部贡献，所以按让权系数缩放
	for _, k := range []string{"curve", "gesture", "breath"} {
		lay[k] *= keep
	}
	ie.lastLayers = lay

	return deltas, ie.currentActionName
}
