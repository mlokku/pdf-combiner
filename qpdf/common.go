package qpdf

/*
#cgo pkg-config: libqpdf
#include <stdlib.h>
#include <qpdf/qpdf-c.h>
*/
import "C"
import (
	"errors"
	"runtime"
	"sync"
)

var gmtx sync.Mutex
var rka = runtime.KeepAlive

func gulk() func() {
	gmtx.Lock()
	return gmtx.Unlock
}

func ptr_nil(p C.qpdf_data) bool {
	return p == nil
}

func check_qpdf_error(p *PDF) error {
	defer rka(p)
	if ptr_nil(p.ptr) {
		return ErrUseAfterFree
	}
	if C.qpdf_has_error(p.ptr) != 1 {
		return nil
	}

	c_er := C.qpdf_get_error(p.ptr)
	c_es := C.qpdf_get_error_full_text(p.ptr, c_er)
	e := errors.New(C.GoString(c_es))

	return e
}
