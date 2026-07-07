package main

import (
	"fmt"
	"strings"
)

func main() {

	lines := []string{
		"Go is fun.",
		"Go is fast.",
		"Go is simple.",
	}
	//loop through all lines in the slice
	//_ means we dont need the index number
	// text holds the actual content of each line
	for _, text := range lines {
		// Replace every occurrence of "Go" with "Golang"
		result := strings.ReplaceAll(text, "Go", "Golang")
		// Print the result
		fmt.Println(result)
	}

}
