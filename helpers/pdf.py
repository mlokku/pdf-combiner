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
from helpers.types import Schema
from pathlib import Path


def process_schema(schema:Schema)->Pdf:
    output = Pdf.new()

    for key,val in schema['files'].items():
        with Pdf.open(Path(key)) as source:
            if val is None:
                output.pages.extend(source.pages)
            else:
                output.pages.extend([source.pages[i] for i in val])

    return output