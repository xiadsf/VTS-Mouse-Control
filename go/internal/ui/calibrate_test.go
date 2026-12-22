package ui

import (
	"path/filepath"
	"strings"
	"testing"

	"vtsmc/internal/version"
)

// go run 的临时文件不能被当成向导起起来；正常路径要带上 --calibrate。
func TestCalibrateCommand(t *testing.T) {
	temp := filepath.Join(t.TempDir(), "go-build123", "b001", "exe", "vtsmc.exe")
	if _, err := calibrateCommand(temp); err == nil {
		t.Fatal("go run 的临时文件应该被拒绝")
	} else if !strings.Contains(err.Error(), "手动运行") {
		t.Errorf("拒绝原因不明确：%v", err)
	}

	exe := filepath.Join(t.TempDir(), "vtsmc.exe")
	cmd, err := calibrateCommand(exe)
	if err != nil {
		t.Fatalf("正常路径不该失败：%v", err)
	}
	if len(cmd.Args) != 2 || cmd.Args[0] != exe || cmd.Args[1] != "--calibrate" {
		t.Errorf("命令行不对：%q", cmd.Args)
	}
}

// 同目录有控制台版 CLI 时要用它：窗口版 exe 读不到 stdin，会得到一个空白控制台。
func TestCalibratePrefersCLIExe(t *testing.T) {
	old := calibrateExists
	defer func() { calibrateExists = old }()

	dir := t.TempDir()
	self := filepath.Join(dir, version.AppENName+".exe")
	cli := filepath.Join(dir, version.AppENName+"-CLI.exe")

	// 1) CLI 存在 → 选它，参数仍是 --calibrate。
	calibrateExists = func(p string) bool { return p == cli }
	if got := calibrateExe(self); got != cli {
		t.Fatalf("calibrateExe = %q，期望控制台版 %q", got, cli)
	}
	cmd, err := calibrateCommandFor(self)
	if err != nil {
		t.Fatalf("组装命令失败：%v", err)
	}
	if len(cmd.Args) != 2 || cmd.Args[0] != cli || cmd.Args[1] != "--calibrate" {
		t.Errorf("命令行不对：%q", cmd.Args)
	}

	// 2) CLI 不存在 → 退回自身。
	calibrateExists = func(string) bool { return false }
	if got := calibrateExe(self); got != self {
		t.Fatalf("calibrateExe = %q，期望退回自身 %q", got, self)
	}
	cmd, err = calibrateCommandFor(self)
	if err != nil {
		t.Fatalf("组装命令失败：%v", err)
	}
	if len(cmd.Args) != 2 || cmd.Args[0] != self || cmd.Args[1] != "--calibrate" {
		t.Errorf("命令行不对：%q", cmd.Args)
	}

	// 3) 退回自身时仍然拒绝 go run 的临时文件。
	temp := filepath.Join(dir, "go-build123", "b001", "exe", "vtsmc.exe")
	if _, err := calibrateCommandFor(temp); err == nil {
		t.Error("go run 的临时文件应该被拒绝")
	}
}
