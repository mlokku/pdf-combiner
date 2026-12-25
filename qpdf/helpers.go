package qpdf

/*
#cgo pkg-config: libqpdf
#include <stdlib.h>
#include <qpdf/qpdf-c.h>
*/
import "C"
import (
	"runtime"
)

func safe_close(p C.qpdf_data) {
	if !ptr_nil(p) {
		C.qpdf_cleanup(&p)
	}
}

func new_pdf() *PDF {
	p := C.qpdf_init()
	C.qpdf_silence_errors(p)
	C.qpdf_set_suppress_warnings(p, 1)
	rv := &PDF{ptr: p}
	rv.rt = runtime.AddCleanup(rv, safe_close, rv.ptr)
	return rv
}

func cleanup_pages(ps []*Page) []error {
	var es []error
	for _, p := range ps {
		es = append(es, page_free_locked(p))
	}
	return es
}
