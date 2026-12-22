// Package state 承载引擎与界面共享的运行时状态（移植自 main.py 的 class AppState）。
package state

import (
	"fmt"
	"os"
	"sync"
	"time"

	"vtsmc/internal/config"
	"vtsmc/internal/params"
)

// Status 是界面上「运行状态」区展示的全部字段。
type Status struct {
	Connected        bool    `json:"connected"`
	Enabled          bool    `json:"enabled"`
	Following        bool    `json:"following"`
	Model            string  `json:"model"`
	ModelID          string  `json:"model_id"`
	ModelParams      int     `json:"model_params"`
	ModelHotkeys     int     `json:"model_hotkeys"`
	ModelExpressions int     `json:"model_expressions"`
	FPS              float64 `json:"fps"`
	Sent             int     `json:"sent"`
	Recv             int     `json:"recv"`
	Mouse            string  `json:"mouse"`
	Normalized       string  `json:"normalized"`
	Angle            string  `json:"angle"`
	// HeadX / HeadY / HeadZ 是最后一帧实际注入的三轴角度（度），
	// 供总览页的姿态罗盘使用；Angle 只是给人看的格式化文本。
	HeadX         float64        `json:"head_x"`
	HeadY         float64        `json:"head_y"`
	HeadZ         float64        `json:"head_z"`
	Curve         string         `json:"curve"`
	CurrentAction string         `json:"current_action"`
	Uptime        string         `json:"uptime"`
	FollowWeight  float64        `json:"follow_weight"`
	Blend         string         `json:"blend"`
	InputMode     string         `json:"input_mode"`
	InputDiag     map[string]any `json:"input_diag"`
	ConfigPath    string         `json:"config_path"`
	ParamMap      []params.Info  `json:"param_map"`
	VTSProbe      map[string]any `json:"vts_probe,omitempty"`
}

// State 是进程内唯一的共享状态。
type State struct {
	mu      sync.RWMutex
	cfg     config.Config
	rev     int64
	paths   config.Paths
	enabled bool
	stop    bool
	restart bool
	probe   bool
	preview []string // 界面请求的试播动作 id（对应 Python 的 STATE.pending_preview）
	logs    []string
	status  Status

	logFile *os.File
}

// New 载入持久化配置并构造状态。
func New() *State {
	paths := config.ResolvePaths()
	cfg, err := config.Load(paths.ConfigPath)
	if err != nil && err != config.ErrNoConfig {
		// 配置损坏时回落到默认值，并把原因写进日志（不阻断启动）。
		cfg = config.Defaults()
	}
	s := &State{cfg: cfg, paths: paths, enabled: cfg.Connection.AutoStart}
	s.status = Status{
		Enabled:       s.enabled,
		Mouse:         "--",
		Normalized:    "--",
		Angle:         "--",
		Curve:         "--",
		CurrentAction: "—",
		Uptime:        "--",
		Blend:         "0.00（淡出）",
		InputMode:     "位置",
		ConfigPath:    paths.ConfigPath,
		ParamMap:      params.InfoRows,
		InputDiag:     map[string]any{},
	}
	if f, ferr := os.OpenFile(paths.LogPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); ferr == nil {
		s.logFile = f
	}
	s.Log("数据目录：" + paths.DataDir)
	s.Log("配置文件：" + paths.ConfigPath)
	if err != nil && err != config.ErrNoConfig {
		s.Log("配置读取失败，已使用默认值：" + err.Error())
	}
	return s
}

// Paths 返回运行路径。
func (s *State) Paths() config.Paths { return s.paths }

// Snapshot 返回配置的深拷贝（相当于 Python 的 copy.deepcopy）。
func (s *State) Snapshot() config.Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg.Clone()
}

// Revision 返回配置版本号，用于「只在变化时重取快照」。
func (s *State) Revision() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.rev
}

// Replace 用新配置替换并落盘。
func (s *State) Replace(c config.Config) {
	s.mu.Lock()
	s.cfg = c
	s.rev++
	s.mu.Unlock()
	s.Save()
}

// Save 把当前配置写入磁盘。
func (s *State) Save() bool {
	s.mu.RLock()
	cfg := s.cfg.Clone()
	s.mu.RUnlock()
	if err := config.Save(s.paths.ConfigPath, cfg); err != nil {
		s.Log("配置写入失败：" + err.Error())
		return false
	}
	return true
}

// Reset 重置某一节（空字符串表示全部）配置。
func (s *State) Reset(section string) {
	d := config.Defaults()
	s.mu.Lock()
	if section != "" {
		s.cfg.SetSection(section, d)
	} else {
		s.cfg = d
	}
	s.rev++
	s.mu.Unlock()
	s.Save()
}

// Enabled 报告引擎是否开启。
func (s *State) Enabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.enabled
}

// SetEnabled 开关引擎。
func (s *State) SetEnabled(v bool) {
	s.mu.Lock()
	s.enabled = v
	s.status.Enabled = v
	s.mu.Unlock()
}

// StopRequested 报告是否收到退出请求。
func (s *State) StopRequested() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stop
}

// RequestStop 请求停止。
func (s *State) RequestStop() {
	s.mu.Lock()
	s.stop = true
	s.mu.Unlock()
}

// RestartRequested 报告是否收到重启请求。
func (s *State) RestartRequested() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.restart
}

// ClearRestart 清除重启标志。
func (s *State) ClearRestart() {
	s.mu.Lock()
	s.restart = false
	s.mu.Unlock()
}

// RequestRestart 请求重启引擎。
func (s *State) RequestRestart() {
	s.mu.Lock()
	s.restart = true
	s.mu.Unlock()
}

// RequestProbe 请求一次性探测 VTS 表情 / 热键。
func (s *State) RequestProbe() {
	s.mu.Lock()
	s.probe = true
	s.mu.Unlock()
}

// PopProbe 取走探测请求。
func (s *State) PopProbe() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.probe
	s.probe = false
	return v
}

// RequestPreview 请求试播一个动作（对应 gui.py 里 E.STATE.pending_preview = aid）。
//
// 界面与引擎不在同一线程：这里只入队，由引擎每帧取走并交给 IdleEngine。
func (s *State) RequestPreview(aid string) {
	s.mu.Lock()
	s.preview = append(s.preview, aid)
	if len(s.preview) > 4 { // 连点多次只播最后一个，避免堆积
		s.preview = s.preview[len(s.preview)-4:]
	}
	s.mu.Unlock()
}

// PopPreview 取走一个待播动作；没有则返回空串。
func (s *State) PopPreview() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.preview) == 0 {
		return ""
	}
	aid := s.preview[0]
	s.preview = s.preview[1:]
	return aid
}

// Log 写一行日志：内存环形缓冲（最近 200 行）+ 文件 + 标准输出。
func (s *State) Log(msg string) {
	line := time.Now().Format("15:04:05") + "  " + msg
	s.mu.Lock()
	s.logs = append(s.logs, line)
	if len(s.logs) > 200 {
		s.logs = s.logs[len(s.logs)-200:]
	}
	f := s.logFile
	s.mu.Unlock()
	fmt.Println(line)
	if f != nil {
		fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02"), line)
	}
}

// Logs 返回最近日志。
func (s *State) Logs() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]string, len(s.logs))
	copy(out, s.logs)
	return out
}

// UpdateStatus 在锁内修改状态字段。
func (s *State) UpdateStatus(fn func(*Status)) {
	s.mu.Lock()
	fn(&s.status)
	s.mu.Unlock()
}

// StatusView 返回状态与日志的快照。
func (s *State) StatusView() (Status, []string) {
	s.mu.RLock()
	st := s.status
	st.Enabled = s.enabled
	logs := make([]string, len(s.logs))
	copy(logs, s.logs)
	s.mu.RUnlock()
	if st.InputDiag == nil {
		st.InputDiag = map[string]any{}
	}
	return st, logs
}

// Close 关闭日志文件。
func (s *State) Close() {
	s.mu.Lock()
	f := s.logFile
	s.logFile = nil
	s.mu.Unlock()
	if f != nil {
		_ = f.Close()
	}
}
