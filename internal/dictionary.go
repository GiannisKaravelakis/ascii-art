package internal

import (
	"bufio"
	"net/http"
)

func FileRead(flagType string) (map[string]string, error) {
	var file *http.Response
	var err error

	switch flagType {
	case "shadow":
		file, err = http.Get("https://platform.zone01.gr/api/content/root/public/subjects/ascii-art/shadow.txt")
	case "thinkertoy":
		file, err = http.Get("https://platform.zone01.gr/api/content/root/public/subjects/ascii-art/thinkertoy.txt")
	default:
		file, err = http.Get("https://platform.zone01.gr/api/content/root/public/subjects/ascii-art/standard.txt")
	}

	if err != nil {
		return nil, err
	}
	defer file.Body.Close()
	asciiMap, err := Dictionary(file)
	if err != nil {
		return nil, err
	}

	return asciiMap, nil
}

func Dictionary(file *http.Response) (map[string]string, error) {
	characters := " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"

	scanner := bufio.NewScanner(file.Body)
	current := 0
	possition := 0
	output := ""
	asciiMap := map[string]string{}

	for scanner.Scan() {
		if current%9 != 0 {
			// if current%8 != 0 {
			output += scanner.Text() + string('\n')
			/*} else {
				output += scanner.Text()
			}*/
			current++
		} else if current != 0 {
			asciiMap[string(characters[possition])] = output
			output = ""
			current++
			possition++
		} else {
			current++
		}
	}
	asciiMap[string(characters[possition])] = output
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return asciiMap, nil
}
