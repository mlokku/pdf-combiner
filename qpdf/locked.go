package qpdf

/*
#cgo pkg-config: libqpdf
#include <stdlib.h>
#include <qpdf/qpdf-c.h>
*/
import "C"

func get_page_locked(p *PDF, i int) (*Page, error) {
	defer rka(p)
	if ptr_nil(p.ptr) {
		return nil, ErrUseAfterFree
	}
	c_i := C.size_t(i)
	c_oh := C.qpdf_get_page_n(p.ptr, c_i)
	e := check_qpdf_error(p)
	if e != nil {
		return nil, e
	}
	return &Page{parent: p, oh: c_oh}, nil
}

func page_free_locked(p *Page) error {
	defer rka(p)
	if p.parent.ptr == nil {
		return ErrUseAfterFree
	}
	C.qpdf_oh_release(p.parent.ptr, p.oh)
	p.oh = 0
	return check_qpdf_error(p.parent)
}

func get_pdf_length_locked(p *PDF) (int, error) {
	defer rka(p)
	if ptr_nil(p.ptr) {
		return 0, ErrUseAfterFree
	}
	l := int(C.qpdf_get_num_pages(p.ptr))
	if l == -1 {
		return 0, check_qpdf_error(p)
	}
	return l, nil
}
