package main

import (
	"flag"
	"log"
	"path/filepath"
	"pdf-combiner/helpers"
	"pdf-combiner/qpdf"
)

func check(e error) {
	if e != nil {
		log.Fatalln(e)
	}
}

func main() {
	pth := flag.String("path", "merged.pdf", "path to output PDF file")
	ord := flag.String("orderfile", "order.txt", "path to file containing the merge order")
	flag.Usage = helpers.HelpMsg
	flag.Parse()

	inf, err := helpers.ParseOrder(*ord)
	if err != nil {
		inf, err = filepath.Glob("*.pdf")
	} else {
		check(err)
	}

	var inpdf []*qpdf.PDF
	for _, s := range inf {
		p, e := qpdf.ReadPDF(s)
		check(e)
		inpdf = append(inpdf, p)
	}
	if len(inpdf) > 0 {
		out, err := helpers.MergePDF(inpdf)
		check(err)

		check(out.Save(*pth))
	}

}
