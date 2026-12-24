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
	"unsafe"
)

var ErrUseAfterFree error = errors.New("attempt to reference deallocated memory")

type PDF struct {
	ptr C.qpdf_data
	rt  runtime.Cleanup
}

type Page struct {
	parent *PDF
	oh     C.qpdf_oh
}

func ReadPDF(f string) (*PDF, error) {
	p := new_pdf()
	if e := check_qpdf_error(p); e != nil {
		p.Close()
		return nil, e
	}
	cf := C.CString(f)
	defer C.free(unsafe.Pointer(cf))
	C.qpdf_read(p.ptr, cf, nil)
	if e := check_qpdf_error(p); e != nil {
		p.Close()
		return nil, e
	}
	return p, nil
}

func EmptyPDF() (*PDF, error) {
	p := new_pdf()
	if e := check_qpdf_error(p); e != nil {
		p.Close()
		return nil, e
	}
	C.qpdf_empty_pdf(p.ptr)
	if e := check_qpdf_error(p); e != nil {
		p.Close()
		return nil, e
	}
	return p, nil
}
