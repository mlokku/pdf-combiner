package helpers

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"pdf-combiner/qpdf"
	"strings"
)

func ParseOrder(f string) ([]string, error) {
	file, err := os.Open(f)
	if err != nil {
		return nil, err
	}

	inf, _ := file.Stat()
	if !inf.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", f)
	}

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasSuffix(line, ".pdf") {
			lines = append(lines, line)
		}
	}

	return lines, scanner.Err()
}

func MergePDF(l []*qpdf.PDF) (*qpdf.PDF, error) {
	dst, err := qpdf.EmptyPDF()
	if err != nil {
		return nil, err
	}

	for _, p := range l {
		pgs, err := p.GetAllPages()
		if err != nil {
			return dst, err
		}

		for _, pg := range pgs {
			e1 := dst.AppendPage(pg)
			e2 := pg.Free()
			err = errors.Join(e1, e2)
			if err != nil {
				return dst, err
			}
		}
	}

	return dst, nil
}

func HelpMsg() {
	out := flag.CommandLine.Output()
	fmt.Fprintf(out, "usage: pdf-combiner [-h] [--path PATH] [--orderfile ORDERFILE]\n\n")
	fmt.Fprintf(out, "CLI tool to merge PDFs\n\n")
	flag.PrintDefaults()
	fmt.Fprintf(out, "\ngithub.com/mlokku/pdf-combiner\n")
}
