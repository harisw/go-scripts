package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/schollz/progressbar/v3"
)

const MAX_CAPACITY = 30 * 1024 * 1024 //10MB

func getOutputStream(filename string) *os.File {
	out, err := os.Create(filename + ".txt")
	if err != nil {
		fmt.Println("Error creating output file: ", err)
		os.Exit(1)
	}
	return out
}

func main() {
	filePath := flag.String("i", "", "Path to the input file")
	start := flag.String("start", "", "Pattern/Filter to match the start lines")
	end := flag.String("end", "", "Pattern/Filter to match the end lines")
	outputThreshold := flag.Int("max-output", 50000, "Maximum lines an output file can contain before created new one")
	flag.Parse()

	if *outputThreshold <= 0 {
		fmt.Println("Please provide a non-negative integer more than 0 for max-output")
		os.Exit(1)
	}

	if *filePath == "" {
		fmt.Println("Please provide a file path using -i")
		os.Exit(1)
	}

	file, err := os.Open(*filePath)
	if err != nil {
		fmt.Println("Error getting file: ", err)
		os.Exit(1)
	}
	defer file.Close()

	outFilename := "output"
	outputFileCount := 1
	out := getOutputStream(outFilename)
	defer out.Close()

	info, err := file.Stat()
	if err != nil {
		fmt.Println("Error getting File info: ", err)
		os.Exit(1)
	}

	fileSize := info.Size()

	bar := progressbar.NewOptions64(
		fileSize,
		progressbar.OptionSetDescription("Processing"),
		progressbar.OptionShowBytes(true),
		progressbar.OptionSetWidth(20),
		progressbar.OptionClearOnFinish(),
	)

	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, MAX_CAPACITY)

	var bytesRead int64

	outputCount := 0
	for scanner.Scan() {
		line := scanner.Text()

		bytesRead += int64(len(line)) + 1
		_ = bar.Set64(bytesRead)

		result := ""
		if *start != "" && *end != "" {
			// Find start and end positions
			startIdx := strings.Index(line, *start)
			endIdx := strings.Index(line, *end)
			if startIdx != -1 && endIdx != -1 && endIdx >= startIdx {
				startIdx += len(*start) + 1 //exclude start Pattern

				result = line[startIdx:endIdx]
			}
		} else if *start != "" {
			if startIdx := strings.Index(line, *start); startIdx != -1 {
				result = line[startIdx:]
			}
		} else {
			if endIdx := strings.Index(line, *end); endIdx != -1 {
				result = line[:endIdx]
			}
		}

		if result != "" {
			if outputCount == *outputThreshold {
				out = getOutputStream(outFilename + strconv.Itoa(outputFileCount))
				outputFileCount++
				outputCount = 0
			}

			result = strings.TrimRight(result, " ") + "\n"
			_, _ = out.WriteString(result)
			outputCount++
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file: ", err)
	}
}
