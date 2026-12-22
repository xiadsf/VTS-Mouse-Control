package engine

import (
	"context"
	"fmt"
	"time"

	"vtsmc/internal/catalog"
	"vtsmc/internal/config"
	"vtsmc/internal/input"
	"vtsmc/internal/motion"
	"vtsmc/internal/params"
	"vtsmc/internal/state"
	"vtsmc/internal/vts"
)

// Loop 持有引擎一次运行期间的组件（对应 Python engine_loop 里的局部对象）。
type Loop struct {
	st   *state.State
	bank *motion.Bank
}

// NewLoop 载入动作曲线库并构造主循环。
func NewLoop(st *state.State) (*Loop, error) {
	bank, err := motion.LoadBank()
	if err == nil {
		st.Log(fmt.Sprintf("MAGIC 曲线库已载入：%d 个档位", len(bank.Profiles())))
	} else {
		// 曲线缺失不应阻断引擎：动作池里的手势仍可用。
		st.Log("警告：未载入任何 MAGIC 曲线，动作池仍可用（" + err.Error() + "）")
	}
	return &Loop{st: st, bank: bank}, nil
}

// Run 是引擎主循环：断线自动重连，直到 StopRequested。
func (l *Loop) Run() {
	st := l.st
	tStart := time.Now()
	for !st.StopRequested() {
		if !st.Enabled() {
			st.UpdateStatus(func(s *state.Status) {
				s.Connected = false
				s.Enabled = false
				s.Following = false
				s.CurrentAction = "—"
				s.FPS = 0
			})
			time.Sleep(200 * time.Millisecond)
			st.ClearRestart()
			continue
		}

		paths := st.Paths()
		cfg := st.Snapshot()
		client := vts.NewClient(cfg, paths.TokenPath, st.Log)
		// 首次连接需要人点 VTS 的授权弹窗，等待时间必须够长：
		// 原来 10s 会在用户还没点之前超时断开，VTS 那边授权窗仍开着，
		// 重连只会拿到 errorID 51（"授权窗口已打开"），永远授权不上。
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		err := client.Connect(ctx)
		cancel()
		if err != nil {
			st.Log("连接 VTS 失败：" + err.Error())
			st.UpdateStatus(func(s *state.Status) { s.Connected = false })
			time.Sleep(2 * time.Second)
			continue
		}
		name, id, nparams := client.ModelInfo()
		st.UpdateStatus(func(s *state.Status) {
			s.Connected, s.Enabled = true, true
			s.Model, s.ModelID, s.ModelParams = name, id, nparams
			if s.Model == "" {
				s.Model = "VTS" // 原实现在界面层兜底
			}
		})
		l.runSession(client, cfg, tStart)
	}
}

// runSession 是连上 VTS 之后的一次完整会话；断开或重启时返回。
func (l *Loop) runSession(client *vts.Client, cfg config.Config, tStart time.Time) {
	st := l.st
	tracker := input.NewTracker()
	rawSource := input.NewRawSource()
	rawSource.Start()
	defer rawSource.Stop()
	router := input.NewRouter(rawSource)
	gaze := NewGazeController()
	blender := &FollowBlender{}
	focusBias := &FocusBias{}
	beatSync := NewBeatSync()
	idle := motion.NewIdleEngine(l.bank)
	defer client.Close()

	rawNote := "不可用"
	if rawSource.Ok {
		rawNote = "可用"
	}
	st.Log(fmt.Sprintf("屏幕 %dx%d · 引擎 %dHz 已启动（跟随为叠加层，Raw Input %s）",
		int(tracker.ScreenW), int(tracker.ScreenH), cfg.Engine.TickHz, rawNote))

	lastT := time.Now()
	fpsT := lastT
	fpsN := 0
	curFPS := 0.0
	t0 := lastT
	var cfgCached *config.Config
	cfgRev := int64(-1)

	stop := func() bool {
		return st.StopRequested() || !st.Enabled() || st.RestartRequested()
	}
	for !stop() {
		now := time.Now()
		dt := Clamp(now.Sub(lastT).Seconds(), 0.0005, 0.1)
		lastT = now
		if cfgCached == nil || st.Revision() != cfgRev {
			c := st.Snapshot()
			cfgCached, cfgRev = &c, st.Revision()
		}
		cfg = *cfgCached
		tick := 1.0 / float64(max(10, cfg.Engine.TickHz))

		// 界面点「试播」时把请求转交给动作引擎（IdleEngine 内部会处理淡入淡出）。
		for {
			aid := st.PopPreview()
			if aid == "" {
				break
			}
			idle.PushPreview(aid)
		}

		pose, info := BuildPose(tracker, gaze, blender, idle, cfg, dt,
			now.Sub(t0).Seconds(), router, focusBias, beatSync)

		values := make([]float64, len(params.Order))
		for i, k := range params.Order {
			values[i] = pose[k]
		}
		if err := client.InjectParams(params.Order, values); err != nil {
			st.Log("发送失败：" + err.Error())
			break
		}

		// 原生表情 / 热键事件（IdleEngine 只排队，这里发送）
		for _, ev := range idle.PopEmotionEvents() {
			ok, why := client.ApplyEmotion(cfg, ev.ID, ev.On)
			name := catalog.ByID[ev.ID].Name
			if name == "" {
				name = ev.ID
			}
			if ok {
				verb := "触发"
				if !ev.On {
					verb = "释放"
				}
				st.Log(verb + "原生表情：" + name)
			} else {
				idle.EmotionNativeOK = false
				st.Log("原生表情失败（" + why + "），后续回落到参数近似：" + name)
			}
		}

		// 界面点「从 VTS 读取」时的一次性探测
		if st.PopProbe() {
			if ex, err := client.ListExpressions(); err == nil {
				hk, herr := client.ListHotkeys()
				files, names := []string{}, []string{}
				if d, ok := ex["data"].(map[string]any); ok {
					if arr, ok := d["expressions"].([]any); ok {
						for _, it := range arr {
							if m, ok := it.(map[string]any); ok {
								if s, ok := m["file"].(string); ok && s != "" {
									files = append(files, s)
								}
							}
						}
					}
				}
				if herr == nil {
					if d, ok := hk["data"].(map[string]any); ok {
						if arr, ok := d["availableHotkeys"].([]any); ok {
							for _, it := range arr {
								if m, ok := it.(map[string]any); ok {
									if s, ok := m["name"].(string); ok && s != "" {
										names = append(names, s)
									}
								}
							}
						}
					}
				}
				st.UpdateStatus(func(s *state.Status) {
					s.VTSProbe = map[string]any{"expressions": files, "hotkeys": names}
					s.ModelExpressions = len(files)
					s.ModelHotkeys = len(names)
				})
				st.Log(fmt.Sprintf("VTS 探测：%d 个表情 / %d 个热键", len(files), len(names)))
			} else {
				st.Log("VTS 探测失败：" + err.Error())
			}
		}

		fpsN++
		if now.Sub(fpsT) >= time.Second {
			curFPS = float64(fpsN) / now.Sub(fpsT).Seconds()
			fpsN = 0
			fpsT = now
			sent, recv := client.Stats()
			st.Log(fmt.Sprintf("注入 %.0f fps | 发 %d 收 %d | %s", curFPS, sent, recv, info.Action))
		}
		sent, recv := client.Stats()
		headX, headY, headZ := pose["FaceAngleX"], pose["FaceAngleY"], pose["FaceAngleZ"]
		infoCopy := info
		fps := curFPS
		uptime := fmt.Sprintf("%ds", int(time.Since(tStart).Seconds()))
		st.UpdateStatus(func(s *state.Status) {
			s.FPS = fps
			s.Sent, s.Recv = sent, recv
			s.Following = infoCopy.Following
			s.CurrentAction = infoCopy.Action
			s.Mouse = infoCopy.Mouse
			s.Normalized = infoCopy.Normalized
			s.Angle = infoCopy.Angle
			s.HeadX, s.HeadY, s.HeadZ = headX, headY, headZ
			s.Curve = infoCopy.Curve
			s.FollowWeight = infoCopy.FollowWeight
			s.Blend = infoCopy.Blend
			s.InputMode = infoCopy.InputMode
			s.InputDiag = infoCopy.InputDiag
			s.Uptime = uptime
		})
		_ = info.Layers

		deadline := now.Add(time.Duration(tick * float64(time.Second)))
		if sl := time.Until(deadline); sl > 0 {
			time.Sleep(sl)
		}
	}

	// 退出前把正在播放的原生表情释放掉，否则表情会永久留在模型上
	for _, ev := range idle.PopEmotionEvents() {
		_, _ = client.ApplyEmotion(cfg, ev.ID, ev.On)
	}
	if idle.ActiveEmotion != "" {
		_, _ = client.ApplyEmotion(cfg, idle.ActiveEmotion, false)
		idle.ActiveEmotion = ""
	}
	st.UpdateStatus(func(s *state.Status) { s.Connected = false })
	st.Log("引擎已停止 / 连接已关闭")
	st.ClearRestart()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
