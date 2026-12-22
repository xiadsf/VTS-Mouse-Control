//go:build !windows

package ui

import "syscall"

func calibrateProcAttr() *syscall.SysProcAttr { return nil }
