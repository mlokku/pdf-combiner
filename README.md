# pdf-combiner
A one-click tool to merge several PDF files into one.

## Usage
```
combiner --orderfile <ORDERFILE> --path <PATH>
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

