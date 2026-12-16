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
An arbitrary selection and order of pages can be specified from
a file by listing single pages and ranges seperated by commas.
Pages will appear in the order they are listed.

#### Valid ranges
Ranges are shorthand to specify several pages without listing 
them. A range consists of 2 numbers seperated by a "-" (U+002D)
character. If the first number is greater than the second, the
pages will be listed in reverse order. Ranges can be chained
together. `2-6-4` is shorthand for `2-6,6-4`. and by extension
`2,3,4,5,6,6,5,4`.  