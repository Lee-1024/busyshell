package main

import (
	"golang.org/x/sys/windows"
	"runtime"
)

const (
	continuous      = 0x80000000
	systemRequired  = 1
	displayRequired = 2
)

var executionState = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetThreadExecutionState")

// Windows associates execution state with the calling OS thread.
func keepAwake() (bool, func()) {
	runtime.LockOSThread()
	old, _, _ := executionState.Call(continuous | systemRequired | displayRequired)
	return old != 0, func() {
		if old != 0 {
			executionState.Call(continuous | old)
		}
		runtime.UnlockOSThread()
	}
}
