package utils

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func ParseInputArray(path string) []int {
	// open the file and create scanner
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error opening file at: ", path, err)
	}
	scanner := bufio.NewScanner(f)

	var result []int
	// Loop over all lines in the file and print them.
	for scanner.Scan() {
		line := scanner.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}
		result = append(result, num)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "shouldn't see an error scanning a txt")
	}

	return result
}
