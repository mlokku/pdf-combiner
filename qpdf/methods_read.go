package qpdf

/*
#cgo pkg-config: libqpdf
#include <stdlib.h>
#include <qpdf/qpdf-c.h>
*/
import "C"
import (
	"errors"
	"fmt"
)

func (p *PDF) Close() {
	defer gulk()()

	if !ptr_nil(p.ptr) {
		p.rt.Stop()
		C.qpdf_cleanup(&p.ptr)
	}
}

func (p *Page) Free() error {
	if p.oh == 0 {
		return nil
	}
	defer gulk()()
	defer rka(p)
	return page_free_locked(p)
}

func (p *PDF) GetPage(i int) (*Page, error) {
	defer rka(p)
	defer gulk()()

	l, e := get_pdf_length_locked(p)
	if e != nil {
		return nil, e
	}

	if i < 0 || i > (l-1) {
		return nil, fmt.Errorf("page index %d is out of range", i)
	}

	return get_page_locked(p, i)
}

func (p *PDF) GetAllPages() ([]*Page, error) {
	defer rka(p)
	defer gulk()()
	if ptr_nil(p.ptr) {
		return nil, ErrUseAfterFree
	}

	l, err := get_pdf_length_locked(p)
	if err != nil {
		return nil, err
	}
	var pgs []*Page
	for i := range l {
		pg, e := get_page_locked(p, i)
		if e != nil {
			es := cleanup_pages(pgs)
			es = append(es, e)
			return nil, errors.Join(es...)
		}
		pgs = append(pgs, pg)
	}

	return pgs, nil
}

func (p *PDF) GetWarns() ([]error, error) {
	defer rka(p)
	defer gulk()()
	if ptr_nil(p.ptr) {
		return nil, ErrUseAfterFree
	}
	var el []error
	for C.qpdf_more_warnings(p.ptr) > 0 {
		c_e := C.qpdf_next_warning(p.ptr)
		c_es := C.qpdf_get_error_full_text(p.ptr, c_e)
		es := errors.New(C.GoString(c_es))
		el = append(el, es)
	}
	return el, nil
}

func (p *PDF) Length() (int, error) {
	defer gulk()()
	defer rka(p)
	if ptr_nil(p.ptr) {
		return -1, ErrUseAfterFree
	}

	l := int(C.qpdf_get_num_pages(p.ptr))

	if l == -1 {
		return -1, check_qpdf_error(p)
	}

	return l, nil

}
