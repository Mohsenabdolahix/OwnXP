//go:build linux

package main

/*
#cgo LDFLAGS: -lsqlite3
#include <sqlite3.h>
#include <stdlib.h>
*/
import "C"
import (
	"fmt"
	"log"
	"os/exec"
	"unsafe"
)

type database struct{ h *C.sqlite3 }

func openDatabase(path string) (*database, error) {
	p := C.CString(path)
	defer C.free(unsafe.Pointer(p))
	d := &database{}
	r := C.sqlite3_open(p, &d.h)
	if r != 0 {
		d.close()
		return nil, fmt.Errorf("SQLite open: %d", r)
	}
	return d, nil
}
func (d *database) close() {
	if d.h != nil {
		C.sqlite3_close(d.h)
		d.h = nil
	}
}
func (d *database) exec(q string) error {
	p := C.CString(q)
	defer C.free(unsafe.Pointer(p))
	r := C.sqlite3_exec(d.h, p, nil, nil, nil)
	if r != 0 {
		return fmt.Errorf("SQLite exec: %d", r)
	}
	return nil
}
func (d *database) row(q string) ([]string, error) {
	p := C.CString(q)
	defer C.free(unsafe.Pointer(p))
	var s *C.sqlite3_stmt
	r := C.sqlite3_prepare_v2(d.h, p, -1, &s, nil)
	if r != 0 {
		return nil, fmt.Errorf("SQLite prepare: %d", r)
	}
	defer C.sqlite3_finalize(s)
	r = C.sqlite3_step(s)
	if r == 101 {
		return nil, nil
	}
	if r != 100 {
		return nil, fmt.Errorf("SQLite step: %d", r)
	}
	var out []string
	for i := C.int(0); i < C.sqlite3_column_count(s); i++ {
		v := C.sqlite3_column_text(s, i)
		out = append(out, C.GoStringN((*C.char)(unsafe.Pointer(v)), C.sqlite3_column_bytes(s, i)))
	}
	return out, nil
}
func (d *database) rows(q string) ([][]string, error) {
	p := C.CString(q)
	defer C.free(unsafe.Pointer(p))
	var s *C.sqlite3_stmt
	r := C.sqlite3_prepare_v2(d.h, p, -1, &s, nil)
	if r != 0 {
		return nil, fmt.Errorf("SQLite prepare: %d", r)
	}
	defer C.sqlite3_finalize(s)
	var all [][]string
	for {
		r = C.sqlite3_step(s)
		if r == 101 {
			return all, nil
		}
		if r != 100 {
			return nil, fmt.Errorf("SQLite step: %d", r)
		}
		var out []string
		for i := C.int(0); i < C.sqlite3_column_count(s); i++ {
			v := C.sqlite3_column_text(s, i)
			out = append(out, C.GoStringN((*C.char)(unsafe.Pointer(v)), C.sqlite3_column_bytes(s, i)))
		}
		all = append(all, out)
	}
}
func showNotice(title, body string) bool { log.Printf("TEST NOTICE: %s: %s", title, body); return true }
func openBrowser(url string) error       { return exec.Command("xdg-open", url).Start() }
