package main

import (
	"fmt"
)

func main() {

	input, banner, err := GetInputAndBanner()
	if err != nil {
		fmt.Println(err)
		return
	}

	if input == "" {
		return
	}

	input = NormalizeInput(input)

	asciiMap, err := LoadBanner(banner)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Validate characters
	if err := ValidateInput(input, asciiMap); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Print(GenerateArt(input, asciiMap))
}
