//go:build windows

package ui

import (
	"path/filepath"
	"testing"
)

// Windows 上向导必须新开一个控制台，否则拿不到交互式 stdin。
func TestCalibrateCommandCreatesConsole(t *testing.T) {
	cmd, err := calibrateCommand(filepath.Join(t.TempDir(), "vtsmc.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if cmd.SysProcAttr == nil || cmd.SysProcAttr.CreationFlags&createNewConsole == 0 {
		t.Fatalf("缺 CREATE_NEW_CONSOLE：%+v", cmd.SysProcAttr)
	}
}
