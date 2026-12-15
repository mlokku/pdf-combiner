'''
    pdf-combiner is a tool that merges PDF files
    Copyright (C) 2026  Manasseh Lokku

    This program is free software: you can redistribute it and/or modify
    it under the terms of the GNU General Public License as published by
    the Free Software Foundation, either version 3 of the License, or
    (at your option) any later version.

    This program is distributed in the hope that it will be useful,
    but WITHOUT ANY WARRANTY; without even the implied warranty of
    MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
    GNU General Public License for more details.

    You should have received a copy of the GNU General Public License
    along with this program.  If not, see <https://www.gnu.org/licenses/>.
'''

from pikepdf import Pdf
from pathlib import Path
from argparse import ArgumentParser


def parse_orderfile(path:Path)->list[Path]:
    with open(path,'r',encoding='utf-8') as f:
        files = [Path(fname) for line in f if (fname := line.strip()).endswith('.pdf')]
    return files


def merge_pdfs(pdf_files:list[Path], output_file:Path)->None:
    merger = Pdf.new()
    for pdf in pdf_files:
        src = Pdf.open(pdf)
        merger.pages.extend(src.pages)
    merger.save(output_file)
    merger.close()


def main():
    parser = ArgumentParser(
        prog='pdf-combiner',
        description='CLI tool to merge PDFs',
        epilog='github.com/mlokku/pdf-combiner'
    )
    parser.add_argument(
        '--path',
        help='path to output PDF file, defaults to merged.pdf',
        type=str,
        default='merged.pdf'
    )
    parser.add_argument(
        '--orderfile', 
        help='path to file containing the merge order, defaults to order.txt',
        type=str,
        default='order.txt'
    )
    args = parser.parse_args()

    if (of_name := Path(args.orderfile)).is_file():
        pdf_files = parse_orderfile(of_name)
    else:
        pdf_files = list(Path.cwd().glob('*.pdf'))

    if pdf_files:
        merge_pdfs(pdf_files, Path(args.path))


if __name__ == '__main__':
    main()