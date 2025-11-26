package internal

func TransformChar(argument string, asciiMap map[string]string) string {
	var outputText string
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
			outputText += string('\n')
		}
	}

	return outputText
}
