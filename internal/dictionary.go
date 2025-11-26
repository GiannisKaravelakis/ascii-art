package internal

import (
	"bufio"
	"os"
)

func FileRead(flagType string) (map[string]string, error) {
	var file *os.File
	var err error

	switch flagType {
	case "shadow":
		file, err = os.Open("https://platform.zone01.gr/api/content/root/public/subjects/ascii-art/shadow.txt")
	case "thinkertoy":
		file, err = os.Open("https://platform.zone01.gr/api/content/root/public/subjects/ascii-art/thinkertoy.txt")
	default:
		file, err = os.Open("https://platform.zone01.gr/api/content/root/public/subjects/ascii-art/standard.txt")
	}

	if err != nil {
		return nil, err
	}
	defer file.Close()

	asciiMap, err := Dictionary(file)
	if err != nil {
		return nil, err
	}

	return asciiMap, nil
}

func Dictionary(file *os.File) (map[string]string, error) {
	characters := " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"

	scanner := bufio.NewScanner(file)
	current := 0
	possition := 0
	output := ""
	asciiMap := map[string]string{}

	for scanner.Scan() {
		if current%9 != 0 {
			output += scanner.Text() + string('\n')
			current++
		} else if current != 0 {
			asciiMap[string(characters[possition])] = output
			output = ""
			current++
			possition++
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return asciiMap, nil
}
