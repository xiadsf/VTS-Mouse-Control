//go:build windows

package ui

import "syscall"

// createNewConsole 是 CREATE_NEW_CONSOLE：没有它，向导拿不到可交互的 stdin/stdout。
const createNewConsole = 0x00000010

func calibrateProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: createNewConsole}
}
