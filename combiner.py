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

import pymupdf
import os

def get_pdf_files(order_file:str|None = None)->list[str]:
    if order_file and os.path.exists(order_file):
        with open(order_file, 'r') as f:
            pdf_files = [line.strip() for line in f if line.strip().lower().endswith('.pdf')]
    else:
        pdf_files = sorted([file for file in os.listdir() if file.lower().endswith('.pdf')])
    return pdf_files

def merge_pdfs(pdf_files:list[str], output_file:str = 'merged.pdf')->None:
    merger = pymupdf.open()
    for pdf in pdf_files:
        merger.insert_pdf(pymupdf.open(pdf))
    merger.save(output_file)
    merger.close()

def main():
    order_file = 'order.txt'
    pdf_files = get_pdf_files(order_file)
    if pdf_files:
        merge_pdfs(pdf_files)

if __name__ == '__main__':
    main()