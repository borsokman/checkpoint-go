package main

import (
	"fmt"
)

func main() {
	fmt.Println(HashCode("A"))
	fmt.Println(HashCode("AB"))
	fmt.Println(HashCode("BAC"))
	fmt.Println(HashCode("Hello World"))
}
func HashCode(dec string) string {

	hashedStr := ""

	for _, ch := range dec {
		newCh := int(ch) + len(dec)%127

		if newCh < 33 {
			newCh += 33
		}
		hashedStr += string(newCh)
	}

	return hashedStr
}
