package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"ascii-art/internal"
)

func main() {
	if len(os.Args) >= 4 {
		fmt.Println("Invalid number of arguments. The program is made to run with exactly one argument. If you want the result to be represented by a different ascii style, you can run the program either using the flag -shadow or -thinkertoy followed by your argument!")
		os.Exit(1)
	}
	shadow := flag.Bool("shadow", false, "enable shadow ascii art")
	thinkertoy := flag.Bool("thinkertoy", false, "enable thinkertoy ascii art")
	standard := flag.Bool("standard", false, "enable standard ascii art")

	flagType := ""

	flag.Parse()

	if *shadow {
		flagType = "shadow"
	} else if *thinkertoy {
		flagType = "thinkertoy"
	} else if *standard {
		flagType = "standard"
	}

	if len(flag.Args()) != 1 {
		fmt.Println("Invalid number of arguments. The program is made to run with exactly one argument. If you want the result to be represented by a different ascii style, you can run the program either using the flag -shadow or -thinkertoy followed by your argument!")
		os.Exit(1)
	}

	argument := flag.Args()[0]
	characters := " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"
	for _, ch := range argument {
		if !strings.Contains(characters, string(ch)) {
			fmt.Println("The argument contained a character that cannot be represented! Valid characters are: ' !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~'.")
			os.Exit(2)
		}
	}

	asciiMap, err := internal.FileRead(flagType)
	if err != nil {
		fmt.Printf("Error during dictionary creation: %v\n", err)
		os.Exit(1)
	}

	output := internal.TransformChar(argument, asciiMap)

	fmt.Print(output)
}
