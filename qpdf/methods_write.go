package qpdf

/*
#cgo pkg-config: libqpdf
#include <stdlib.h>
#include <qpdf/qpdf-c.h>
*/
import "C"
import (
	"errors"
	"unsafe"
)

func (p *PDF) AppendPage(d *Page) error {
	defer rka(p)
	defer rka(d)
	defer gulk()()
	if p.ptr == nil || d.parent.ptr == nil || d.oh == 0 {
		return ErrUseAfterFree
	}
	C.qpdf_add_page(p.ptr, d.parent.ptr, d.oh, 0)
	return errors.Join(check_qpdf_error(p), check_qpdf_error(d.parent))
}

func (p *PDF) Save(f string) error {
	defer gulk()()
	defer rka(p)

	c_f := C.CString(f)
	defer C.free(unsafe.Pointer(c_f))

	C.qpdf_init_write(p.ptr, c_f)
	if e := check_qpdf_error(p); e != nil {
		return e
	}

	C.qpdf_write(p.ptr)
	return check_qpdf_error(p)
}
