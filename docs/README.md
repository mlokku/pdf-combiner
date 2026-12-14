# pdf-combiner
A one-click tool to merge several PDF files into one.

## Instructions
```
python combiner.py --orderfile <ORDERFILE> --path <PATH>
```
### Order PDFs (Optional)
You may optionally use an orderfile to specify the order of the PDFs in
the merged file. Place each file name on a separate line and the PDFs will
be merged in that order. Ensure the file names contain the .pdf extension.

The default path for an orderfile is `order.txt`, but you may pass an 
arbitrary name using the `--orderfile` option.

### Compiled Binary
 1. Place the executable in same directory as the source PDFs
 2. Run the executable

### Python Script
1. Run `pip install pymupdf`
2. Run `combiner.py` in the same directory as the source PDFs

The default output path is `merged.pdf`, but you may pass a custom
filename using the `--path` option.