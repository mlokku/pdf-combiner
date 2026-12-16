# pdf-combiner
A one-click tool to merge several PDF files into one.

## Usage
```
python combiner.py SCHEMA_FILE
```
or
```
combiner.exe SCHEMA_FILE
```

## Schema File
The program requires a schema file in YAML to define the merge
behaviour. A minimal schema file would look like this.
```yaml
output: output_file_path
files:
    file1:
    file2:
```
The schmea above concatenates `file1` and `file2` and saves the
result in `output_file_path`. For more control over merge
behaviour, you can choose to only select a subset of pages from
a file. The schema below places `file2` below pages 1, 4, 6, 7,
8, and 9 from `file1`.
```yaml
output: output_file_path
files:
    file1: 1,4,6-9
    file2:
```

### Page Selection
An arbitrary number of pages can be selected from a file by
mixing and matching single pages and ranges of multiple pages.
However, there are certain limitations in specifying the
particular pages to draw frim a file. As such, a `file:`
directive specifies which pages to draw, and includes a single
copy of each in ascending order.

#### Duplicates
Duplicate pages in a single block are ignored. `file1: 1,5,6-8`,
and `file1: 1,5,6,6,7,8,6-8` will result in identical output.

#### Ordering Within a File
Pages from a file are always processed in aschending order.
`file1: 1,3,6-8` and `file1: 6-8,1,3` produce identical outputs.

#### Valid Ranges
A range of pages must include two numbers seperated by the '-'
(`0x2D`) character. The smaller number must appear before the
larger. `file1: 4-9` is valid, while `file1: 9-4` and `file1:4-9-12`
will result in undefined behaviour.