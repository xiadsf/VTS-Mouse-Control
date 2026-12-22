// Command vtsmc 是 Go 版 VTS 无面捕插件的入口。
//
// 对应原 Python 的 main.py（引擎 + 调试命令）与 gui.py（桌面界面）。
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"vtsmc/internal/config"
	"vtsmc/internal/engine"
	"vtsmc/internal/state"
	"vtsmc/internal/ui"
	"vtsmc/internal/version"
)

func main() {
	var (
		showVersion = flag.Bool("version", false, "打印版本号")
		headless    = flag.Bool("headless", false, "只跑引擎，不开窗口")
		gui         = flag.Bool("gui", false, "打开桌面控制面板（MyGo 原生 UI）")
		page        = flag.String("page", "", "启动后直接打开某一页（overview/follow/idle/game/settings/logs/about）")
		diag        = flag.Bool("diag", false, "打印诊断信息后退出")
		calibrate   = flag.Bool("calibrate", false, "打开安全限幅标定向导（交互式，需要 VTS 在跑）")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("%s (%s) v%s\n", version.AppName, version.AppENName, version.AppVersion)
		return
	}

	st := state.New()
	defer st.Close()

	if *diag {
		runDiag(st)
		return
	}
	if *calibrate {
		runCalibrate(st)
		return
	}

	switch {
	case *headless:
		runEngine(st)
	case *gui || *page != "":
		// 界面由 internal/ui 提供，主线程必须是 UI 线程。
		runGUI(st, *page)
	default:
		runGUI(st, "")
	}
}

// runEngine 只跑引擎（对应 python main.py --headless）。
func runEngine(st *state.State) {
	loop, err := engine.NewLoop(st)
	if err != nil {
		st.Log("引擎初始化失败：" + err.Error())
		return
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		st.Log("收到退出信号，正在停止引擎……")
		st.RequestStop()
	}()
	st.SetEnabled(true)
	loop.Run()
}

// runGUI 打开桌面控制面板，并在后台启动引擎（对应 python gui.py + 引擎线程）。
//
// 界面只负责开窗，引擎必须有人拉起来：这里先起引擎协程，窗口关闭后再请求停止。
func runGUI(st *state.State, page string) {
	if loop, err := engine.NewLoop(st); err == nil {
		go loop.Run()
	} else {
		st.Log("引擎初始化失败：" + err.Error())
	}
	ui.Run(st, page) // 阻塞到窗口关闭
	st.RequestStop() // 让引擎协程干净退出（会释放原生表情）
}

// runDiag 打印环境与配置诊断（对应 python main.py --diag）。
func runDiag(st *state.State) {
	p := st.Paths()
	cfg := st.Snapshot()
	fmt.Printf("版本        : %s v%s\n", version.AppENName, version.AppVersion)
	fmt.Printf("数据目录    : %s\n", p.DataDir)
	fmt.Printf("配置文件    : %s\n", p.ConfigPath)
	fmt.Printf("令牌文件    : %s\n", p.TokenPath)
	fmt.Printf("运行日志    : %s\n", p.LogPath)
	fmt.Printf("VTS 目标    : ws://%s:%d\n", cfg.Connection.Host, cfg.Connection.Port)
	fmt.Printf("引擎频率    : %d Hz\n", cfg.Engine.TickHz)
	fmt.Printf("动作数量    : %d\n", len(cfg.Idle.Actions))
	_ = config.Defaults
}
