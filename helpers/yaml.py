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

from yaml import safe_load

from io import TextIOWrapper
from helpers.types import Schema

def parse_page_string (string:str)->list[int]:
    bounds = string.split("-")
    
    if len(bounds) == 1:
        return [int(bounds[0])]
    
    lower = int(bounds[0])
    upper = int(bounds[1])
    spread:list[int] = []

    for i in range(lower,upper):
        spread.append(i)
    spread.append(upper)
    
    return spread

def parse_page_block (block:str)->list[int]:
    result:list[int] = []
    sections = block.split(",")

    for s in sections:
        result.extend(parse_page_string(s))

    return result

def parse_yaml(file:TextIOWrapper)->Schema:
    data = safe_load(file)
    template:Schema ={
        'output':data['output'],
        'files':{}
    }

    for key,value in data['files'].items():
        subsection = None
        if value is not None:
            subsection = parse_page_block(str(value))
        
        template['files'][key] = subsection

    return template
