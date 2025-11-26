package main

import (
	"flag"
	"fmt"
	"os"

	"ascii-art/internal"
)

func main() {
	if len(os.Args) >= 4 {
		fmt.Println("Invalid number of arguments. The program is made to run with exactly one argument. If you want the result to be represented by a different ascii style, you can run the program either using the flag -shadow or -thinkertoy followed by your argument!")
		os.Exit(1)
	}
	shadow := flag.Bool("shadow", false, "enable shadow")
	thinkertoy := flag.Bool("thinkertoy", false, "enable thinkertoy")
	flagType := ""

	flag.Parse()

	if *shadow {
		flagType = "shadow"
	} else if *thinkertoy {
		flagType = "thinkertoy"
	}
	if len(flag.Args()) != 1 {
		fmt.Println("Invalid number of arguments. The program is made to run with exactly one argument. If you want the result to be represented by a different ascii style, you can run the program either using the flag -shadow or -thinkertoy followed by your argument!")
		os.Exit(1)
	}
	argument := flag.Args()[0]
	asciiMap, err := internal.FileRead(flagType)
	if err != nil {
		fmt.Printf("Error during dictionary creation: %v\n", err)
		os.Exit(1)
	}

	output := internal.TransformChar(argument, asciiMap)

	fmt.Print(output)
}
