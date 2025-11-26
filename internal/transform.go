package internal

import (
	"strings"
)

func TransformChar(argument string, asciiMap map[string]string) string {
	var outputText string
	argumentSlpit := strings.Split(argument, "\\n")
	for index, argument := range argumentSlpit {
		if len(argument) != 0 {
			for i := range 8 {
				for _, ch := range argument {
					n := 0
					for _, char := range asciiMap[string(ch)] {
						if char == '\n' {
							n++
						}
						if n > i {
							break
						}
						if n == i && char != '\n' {
							outputText += string(char)
						}
					}
				}
				if i != 7 {
					outputText += "\n"
				}
			}
		}
		if index != len(argumentSlpit)-1 {
			outputText += "\n"
		}
	}
	return outputText
}
