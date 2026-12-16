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

from pathlib import Path
from argparse import ArgumentParser
from helpers import process_schema,parse_yaml


def main():
    parser = ArgumentParser(
        prog='pdf-combiner',
        description='CLI tool to merge PDFs',
        epilog='github.com/mlokku/pdf-combiner'
    )
    parser.add_argument(
        'schema',
        help='the YAML file with the merge schema',
        type=str,
    )
    args = parser.parse_args()

    with open (Path(args.schema), 'r', encoding='utf-8') as f:
        schema = parse_yaml(f)

    result = process_schema(schema)
    result.save(Path(schema['output']))
    result.close()


if __name__ == '__main__':
    main()