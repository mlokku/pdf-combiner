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

from pikepdf import Page,Pdf
from helpers.types import Schema
from pathlib import Path

def pdf_extract_pages(file:Pdf, page_list:list[int])->Pdf:
    output:list[Page] = []

    for i,p in enumerate(file.pages):
        if (i+1) in page_list:
            output.append(p)

    result = Pdf.new()
    result.pages.extend(output)

    return result

def process_schema(schema:Schema)->Pdf:
    output = Pdf.new()

    for key,val in schema['files'].items():
        with Pdf.open(Path(key)) as source:
            if val is None:
                output.pages.extend(source.pages)
            else:
                output.pages.extend(pdf_extract_pages(source,val).pages)

    return output