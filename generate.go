package main

import "strings"

func GenerateArt(input string, asciiMap map[rune][]string) string {
	if input == "" {
		return ""
	}

	splitInput := strings.Split(input, "\n")
	lastIndex := len(splitInput) - 1
	var result strings.Builder

	for i, line := range splitInput {
		if line == "" {
			if i == lastIndex {
				break
			}
			result.WriteByte('\n')
			continue
		}

		rows := make([]string, 8)

		for _, ch := range line {
			for j, artLine := range asciiMap[ch] {
				rows[j] += artLine
			}
		}

		for _, row := range rows {
			result.WriteString(row)
			result.WriteByte('\n')
		}

		if i+1 == lastIndex && splitInput[lastIndex] == "" {
			result.WriteByte('\n')
			break
		}
	}
	return result.String()
}
