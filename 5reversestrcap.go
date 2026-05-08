package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) < 1 {
		return
	}

}

func ReverseStrCap(str string) {

	inWord := false

	for _, ch := range str {
		if ch == ' ' {
			inWord = true
		} else if inWord

	}

}
