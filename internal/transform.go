package transform

import "fmt"

func TransformChar(text string) {
	A := `           
    /\     
   /  \    
  / /\ \   
 / ____ \  
/_/    \_\ 
           
           `

	B := ` ____
|  _ \
| |_) |
|  _ <
| |_) |
|____/

        `

	var outputText string
	for i := 1; i <= 8; i++ {
		n := 1
		for _, char := range A {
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
		n = 1
		for _, char := range B {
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
		if i != 8 {
			outputText += "\n"
		}
	}
	fmt.Print(outputText)
}
