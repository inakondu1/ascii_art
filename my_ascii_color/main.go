package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]

	// 1. Strict Requirement: Format validation & Usage Output
	if len(args) < 1 || len(args) > 4 {
		printUsage()
		return
	}

	var colorFlag, subStr, inputStr string
	bannerFile := "standard.txt" // default

	// Parse based on your specific requirements
	if len(args) == 1 {
		if strings.HasPrefix(args[0], "--color=") {
			printUsage()
			return
		}
		inputStr = args[0]
	} else if len(args) == 2 {
		// e.g., go run . --color=red "something"
		colorFlag, inputStr = args[0], args[1]
	} else if len(args) == 3 {
		// e.g., go run . --color=red "thing" "something"
		colorFlag, subStr, inputStr = args[0], args[1], args[2]
	} else if len(args) == 4 {
		// If you also need to support passing a custom banner file at the end
		colorFlag, subStr, inputStr, bannerFile = args[0], args[1], args[2], args[3]
	}

	// 2. Validate and Parse the --color= flag
	var colorCode string
	if colorFlag != "" {
		if !strings.HasPrefix(colorFlag, "--color=") || len(colorFlag) <= 8 {
			printUsage()
			return
		}
		colorName := strings.ToLower(colorFlag[8:])
		colors := map[string]string{
			"red": "\033[31m", "green": "\033[32m", "yellow": "\033[33m",
			"blue": "\033[34m", "magenta": "\033[35m", "cyan": "\033[36m",
		}
		var exists bool
		colorCode, exists = colors[colorName]
		if !exists {
			fmt.Printf("Error: Color '%s' not supported.\n", colorName)
			return
		}
	}

	// If no specific substring is given, color the entire string
	if colorFlag != "" && subStr == "" {
		subStr = inputStr
	}

	// 3. Read Banner Data
	data, err := os.ReadFile(bannerFile)
	if err != nil {
		fmt.Printf("Error: Could not read %s\n", bannerFile)
		return
	}
	fileContent := strings.ReplaceAll(string(data), "\r\n", "\n")
	bannerLines := strings.Split(fileContent, "\n")

	// 4. Generate Art with Newlines & Color Splits
	arguments := strings.Split(inputStr, "\\n")

	for _, word := range arguments {
		if word == "" {
			fmt.Println()
			continue
		}

		// Split the line into chunks by the targeted substring
		parts := strings.Split(word, subStr)

		for row := 0; row < 8; row++ {
			for idx, part := range parts {
				// Print normal uncolored part character by character
				for i := 0; i < len(part); i++ {
					printCharRow(part[i], row, bannerLines)
				}

				// If there's another part left, it means the colored substring goes here
				if idx < len(parts)-1 {
					if colorCode != "" {
						fmt.Print(colorCode)
					}
					for i := 0; i < len(subStr); i++ {
						printCharRow(subStr[i], row, bannerLines)
					}
					if colorCode != "" {
						fmt.Print("\033[0m")
					} // Reset right away
				}
			}
			fmt.Println()
		}
	}
}

// Helper to keep code dry and read your index mapping
func printCharRow(char byte, row int, bannerLines []string) {
	startingLine := (int(char)-32)*9 + 1
	fmt.Print(bannerLines[startingLine+row])
}

func printUsage() {
	fmt.Println("Usage: go run . [OPTION] [STRING]\n")
	fmt.Println("EX: go run . --color=<color> <substring to be colored> \"something\"")
}
