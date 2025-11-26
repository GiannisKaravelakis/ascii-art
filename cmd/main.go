package main

import (
	"flag"

	"ascii-art/internal"
)

func main() {
	shadow := flag.Bool("shadow", false, "enable shadow")
	thinkertoy := flag.Bool("thinkertoy", false, "enable thinkertoy")
	flagType := ""

	flag.Parse()

	if *shadow {
		flagType = "shadow"
	} else if *thinkertoy {
		flagType = "thinkertoy"
	}
	argument := flag.Args()[0]

	asciiMap, err := internal.FileRead(flagType)
}

// text := " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"
//text2 := "1234" + string('\n') + "5678"
/*for _, ch := range text {
	fmt.Println(string(ch))
}*/
//fmt.Println(text2)
