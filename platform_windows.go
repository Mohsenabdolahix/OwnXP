//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var sqlite = syscall.NewLazyDLL("winsqlite3.dll")
var pOpen = sqlite.NewProc("sqlite3_open")
var pClose = sqlite.NewProc("sqlite3_close")
var pExec = sqlite.NewProc("sqlite3_exec")
var pPrepare = sqlite.NewProc("sqlite3_prepare_v2")
var pStep = sqlite.NewProc("sqlite3_step")
var pColumn = sqlite.NewProc("sqlite3_column_text")
var pBytes = sqlite.NewProc("sqlite3_column_bytes")
var pCount = sqlite.NewProc("sqlite3_column_count")
var pFinalize = sqlite.NewProc("sqlite3_finalize")

type database struct{ h uintptr }

func openDatabase(path string) (*database, error) {
	if e := sqlite.Load(); e != nil {
		return nil, e
	}
	b, e := syscall.BytePtrFromString(path)
	if e != nil {
		return nil, e
	}
	d := &database{}
	r, _, _ := pOpen.Call(uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(&d.h)))
	runtime.KeepAlive(b)
	if r != 0 {
		d.close()
		return nil, fmt.Errorf("SQLite open failed: %d", r)
	}
	return d, nil
}
func (d *database) close() {
	if d.h != 0 {
		pClose.Call(d.h)
		d.h = 0
	}
}
func (d *database) exec(q string) error {
	b, e := syscall.BytePtrFromString(q)
	if e != nil {
		return e
	}
	r, _, _ := pExec.Call(d.h, uintptr(unsafe.Pointer(b)), 0, 0, 0)
	runtime.KeepAlive(b)
	if r != 0 {
		return fmt.Errorf("SQLite exec: %d", r)
	}
	return nil
}
func (d *database) row(q string) ([]string, error) {
	b, e := syscall.BytePtrFromString(q)
	if e != nil {
		return nil, e
	}
	var stmt uintptr
	r, _, _ := pPrepare.Call(d.h, uintptr(unsafe.Pointer(b)), ^uintptr(0), uintptr(unsafe.Pointer(&stmt)), 0)
	runtime.KeepAlive(b)
	if r != 0 {
		return nil, fmt.Errorf("SQLite prepare: %d", r)
	}
	defer pFinalize.Call(stmt)
	r, _, _ = pStep.Call(stmt)
	if r == 101 {
		return nil, nil
	}
	if r != 100 {
		return nil, fmt.Errorf("SQLite step: %d", r)
	}
	n, _, _ := pCount.Call(stmt)
	out := []string{}
	for i := uintptr(0); i < n; i++ {
		p, _, _ := pColumn.Call(stmt, i)
		size, _, _ := pBytes.Call(stmt, i)
		v := ""
		if p != 0 && size > 0 {
			v = string(unsafe.Slice((*byte)(unsafe.Pointer(p)), int(size)))
		}
		out = append(out, v)
	}
	return out, nil
}
func (d *database) rows(q string) ([][]string, error) {
	b, e := syscall.BytePtrFromString(q)
	if e != nil {
		return nil, e
	}
	var stmt uintptr
	r, _, _ := pPrepare.Call(d.h, uintptr(unsafe.Pointer(b)), ^uintptr(0), uintptr(unsafe.Pointer(&stmt)), 0)
	runtime.KeepAlive(b)
	if r != 0 {
		return nil, fmt.Errorf("SQLite prepare: %d", r)
	}
	defer pFinalize.Call(stmt)
	var all [][]string
	for {
		r, _, _ = pStep.Call(stmt)
		if r == 101 {
			return all, nil
		}
		if r != 100 {
			return nil, fmt.Errorf("SQLite step: %d", r)
		}
		n, _, _ := pCount.Call(stmt)
		out := []string{}
		for i := uintptr(0); i < n; i++ {
			p, _, _ := pColumn.Call(stmt, i)
			size, _, _ := pBytes.Call(stmt, i)
			v := ""
			if p != 0 && size > 0 {
				v = string(unsafe.Slice((*byte)(unsafe.Pointer(p)), int(size)))
			}
			out = append(out, v)
		}
		all = append(all, out)
	}
}
func showNotice(title, body string) bool {
	t, _ := syscall.UTF16PtrFromString(title)
	b, _ := syscall.UTF16PtrFromString(body)
	r, _, _ := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(t)), 0x00010000|0x00040000|0x40)
	runtime.KeepAlive(t)
	runtime.KeepAlive(b)
	return r != 0
}
func openBrowser(url string) error {
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
		if base == "" {
			continue
		}
		p := filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe")
		if _, e := os.Stat(p); e == nil {
			if e = exec.Command(p, "--app="+url).Start(); e == nil {
				return nil
			}
		}
	}
	p, _ := syscall.UTF16PtrFromString("open")
	u, _ := syscall.UTF16PtrFromString(url)
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(u)), 0, 0, 1)
	runtime.KeepAlive(p)
	runtime.KeepAlive(u)
	if r <= 32 {
		return fmt.Errorf("Open browser: %d", r)
	}
	return nil
}
