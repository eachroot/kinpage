//go:build windows

package main

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"unsafe"
)

func showStartupError(err error) {
	text, _ := windows.UTF16PtrFromString(err.Error())
	title, _ := windows.UTF16PtrFromString("KinPage")
	windows.NewLazySystemDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
}

func acquireUpdateLock() (func(), error) {
	// Protocol 2 locks must use the exact case used by released installers.
	name, _ := windows.UTF16PtrFromString(`Global\Kinpage-Installer-Transaction-v2`)
	h, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if h != 0 {
			windows.CloseHandle(h)
		}
		return nil, fmt.Errorf("邻页（KinPage）正在安装、升级或卸载，也可能已有另一个邻页进程在运行。请等操作完成，或退出正在运行的邻页后再试。")
	}
	if err != nil {
		return nil, err
	}
	return func() { windows.CloseHandle(h) }, nil
}
