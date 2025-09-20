package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// Check command line arguments
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run sortet.go <input_file.txt>")
		fmt.Println("Example: go run sortet.go Input/Angka.txt")
		fmt.Println("         go run sortet.go Input/numbers.txt")
		os.Exit(1)
	}

	// Get input file from command line argument
	inputFile := os.Args[1]

	// Check if file exists
	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		fmt.Printf("Error: File '%s' does not exist\n", inputFile)
		os.Exit(1)
	}

	fmt.Printf("Reading numbers from: %s\n", inputFile)

	// Read numbers from file
	numbers, err := readNumbersFromFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	if len(numbers) == 0 {
		fmt.Println("Warning: No valid numbers found in the file")
		os.Exit(1)
	}

	// Sort numbers from smallest to largest
	sort.Ints(numbers)

	// Create output filename
	outputFile := createOutputFilename(inputFile)

	// Write sorted numbers to output file
	err = writeNumbersToFile(outputFile, numbers)
	if err != nil {
		fmt.Printf("Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Numbers sorted successfully! Output saved to: %s\n", outputFile)
	fmt.Printf("Total numbers processed: %d\n", len(numbers))
	fmt.Printf("Sorted numbers: %v\n", numbers)
}

// readNumbersFromFile reads numbers from a text file
func readNumbersFromFile(filename string) ([]int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var numbers []int
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue // Skip empty lines
		}

		// Convert string to integer
		num, err := strconv.Atoi(line)
		if err != nil {
			fmt.Printf("Warning: Skipping invalid number '%s': %v\n", line, err)
			continue
		}

		numbers = append(numbers, num)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return numbers, nil
}

// createOutputFilename creates output filename by adding _sorted before the extension
func createOutputFilename(inputFile string) string {
	// Get the base filename without path
	baseName := filepath.Base(inputFile)

	// Find the last dot in the filename
	lastDot := strings.LastIndex(baseName, ".")

	// If no extension found, just add _sorted
	if lastDot == -1 {
		return filepath.Join("output", baseName+"_sorted")
	}

	// Split filename and extension
	name := baseName[:lastDot]
	ext := baseName[lastDot:]

	// Create output directory if it doesn't exist
	os.MkdirAll("Output", 0755)

	// Return Output/filename_sorted.extension
	return filepath.Join("Output", name+"_sorted"+ext)
}

// writeNumbersToFile writes numbers to a text file
func writeNumbersToFile(filename string, numbers []int) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	for _, num := range numbers {
		_, err := writer.WriteString(fmt.Sprintf("%d\n", num))
		if err != nil {
			return err
		}
	}

	return nil
}
