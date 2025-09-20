# Number Sorter

A simple Go program that reads numbers from a text file, sorts them in ascending order, and saves the sorted numbers to an output file.

## Features

- Reads numbers from any text file
- Sorts numbers in ascending order (smallest to largest)
- Handles invalid input gracefully (skips non-numeric lines with warnings)
- Automatically creates output directory if it doesn't exist
- Generates output filename by adding `_sorted` before the file extension
- Provides detailed console output showing progress and results

## Project Structure

```
1# Program/
├── Input/                    # Input files directory
│   ├── Angka.txt            # Sample input file 1
│   └── test_numbers.txt     # Sample input file 2
├── Output/                  # Output files directory
│   ├── Angka_sorted.txt     # Sorted output from Angka.txt
│   └── test_numbers_sorted.txt # Sorted output from test_numbers.txt
├── sortet.go               # Main Go program
└── README.md               # This file
```

## Requirements

- Go 1.11 or later
- Text files containing numbers (one number per line)

## Usage

### Basic Usage

```bash
go run sortet.go <input_file.txt>
```

### Examples

```bash
# Sort numbers from Angka.txt
go run sortet.go Input/Angka.txt

# Sort numbers from test_numbers.txt
go run sortet.go Input/test_numbers.txt

# Sort numbers from any text file
go run sortet.go path/to/your/numbers.txt
```

### Expected Output

```
Reading numbers from: Input/Angka.txt
Numbers sorted successfully! Output saved to: Output/Angka_sorted.txt
Total numbers processed: 7
Sorted numbers: [45 123 245 245 334 2420 11000]
```

## Input File Format

The program expects text files with the following format:
- One number per line
- Empty lines are ignored
- Invalid lines (non-numeric) are skipped with warnings
- Numbers can be any valid integer

### Example Input File
```
245
45
11000
123
2420
334
245
```

## Output

The program creates sorted output files in the `Output/` directory with the naming convention:
- Input: `filename.txt` → Output: `Output/filename_sorted.txt`
- Input: `data.numbers` → Output: `Output/data_sorted.numbers`

### Example Output File
```
45
123
245
245
334
2420
11000
```

## Error Handling

The program includes comprehensive error handling for:
- Missing command line arguments
- Non-existent input files
- File reading/writing errors
- Invalid number formats (skipped with warnings)
- Empty input files

## Building and Running

### Run directly with Go
```bash
go run sortet.go Input/Angka.txt
```

### Build executable
```bash
go build -o sorter.exe sortet.go
./sorter.exe Input/Angka.txt
```

## Sample Data

The project includes two sample input files:

1. **Angka.txt**: Contains 7 numbers including duplicates
2. **test_numbers.txt**: Contains 8 numbers including duplicates

Both files demonstrate the sorting functionality with various number ranges and duplicate values.

## License

This project is open source and available under the MIT License.
