package ui

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"

	"vtsmc/internal/version"
)

// 标定向导（cmd/vtsmc --calibrate）要独占 VTS 连接，还要交互式 stdin，
// 所以界面只能另起一个独立控制台进程（对应 gui.py 的 Api.open_calibrate）。
//
// 注意：MyGo 打出来的 exe 是窗口子系统程序（windowsgui），命令行里看不到输出、
// 也读不到 stdin，直接用它起 --calibrate 只会得到一片空白的新控制台。
// 打包脚本会在同目录多放一个控制台子系统程序（VTS-Mouse-Control-CLI.exe），
// 向导优先用它（对应 Python 版单独的 VTS-Mouse-Control-CLI.exe）。

// startCalibrate 起向导；测试里会替换掉，避免真的拉进程。
var startCalibrate = launchCalibrate

// calibrateExists 判断文件是否存在；测试里会替换掉，不依赖磁盘。
var calibrateExists = func(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// errGoRunTemp 表示可执行文件是 go run 的临时文件，起不了可交互的控制台。
var errGoRunTemp = errors.New("当前是 go run 的临时可执行文件，请改用打包好的 exe，或手动运行：go run ./cmd/vtsmc --calibrate")

// cliPathFor 返回与 exe 同目录的控制台版可执行文件路径。
func cliPathFor(exe string) string {
	return filepath.Join(filepath.Dir(exe), version.AppENName+"-CLI.exe")
}

// calibrateExe 选出启动向导的可执行文件：
// 优先同目录的控制台版 CLI（窗口版读不到 stdin），没有才退回自身。
func calibrateExe(self string) string {
	cli := cliPathFor(self)
	if calibrateExists(cli) {
		return cli
	}
	return self
}

// launchCalibrate 用合适的可执行文件起一个独立的标定向导窗口。
func launchCalibrate() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd, err := calibrateCommandFor(exe)
	if err != nil {
		return err
	}
	// Start 而不是 Wait：向导是长驻交互进程，界面不能被它卡住。
	return cmd.Start()
}

// calibrateCommandFor 为当前可执行文件组装向导命令（先挑控制台版 CLI）。
func calibrateCommandFor(self string) (*exec.Cmd, error) {
	return calibrateCommand(calibrateExe(self))
}

// calibrateCommand 组装向导命令；go run 的临时文件直接拒绝。
func calibrateCommand(exe string) (*exec.Cmd, error) {
	if isGoRunTemp(exe) {
		return nil, errGoRunTemp
	}
	cmd := exec.Command(exe, "--calibrate")
	cmd.SysProcAttr = calibrateProcAttr()
	return cmd, nil
}

// isGoRunTemp 判断可执行文件是不是 go run 生成的临时文件：
// Windows 是 %TEMP%/go-buildNNN/b001/exe/vtsmc.exe，类 Unix 是 /tmp/go-buildNNN/b001/exe/vtsmc。
func isGoRunTemp(exe string) bool {
	p := strings.ToLower(filepath.ToSlash(exe))
	if strings.Contains(p, "go-build") {
		return true
	}
	return strings.Contains(p, "/exe/") && strings.Contains(p, "/b0")
}

// calibrateBlock 是「模型安全限幅」卡片底部的标定入口。
func (a *App) calibrateBlock() {
	ui.Divider()
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text("这组阈值是本机实测硬编码：换模型后「Y 轴拉长 / 莫名张嘴」可能就不在同一个数值上了。" +
			"标定向导会独占 VTS 连接，在独立控制台窗口里逐轴推进，你按回车保留或输入数字改，写入前自动备份配置。").Style(hintStyle)
		buttons(func() {
			ui.Button("打开标定向导（独立窗口）").OnClick(func() { a.openCalibrate() })
		})
	})
}

// openCalibrate 起标定向导，失败时写日志并在窗口里提示原因。
func (a *App) openCalibrate() {
	if !calibrateHasCLI() {
		a.log("未找到同目录的 " + version.AppENName + "-CLI.exe：标定窗口可能没有输出，请先用 build.ps1 打包")
	}
	if err := startCalibrate(); err != nil {
		a.log("启动标定向导失败：" + err.Error())
		if c := ui.Current(); c != nil {
			c.Toast("启动标定向导失败：" + err.Error())
		}
		return
	}
	a.log("已打开标定向导（独立窗口）")
}

// calibrateHasCLI 报告同目录有没有控制台版可执行文件。
func calibrateHasCLI() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	return calibrateExists(cliPathFor(exe))
}
