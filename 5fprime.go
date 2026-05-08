package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) != 2 {
		return
	}

	n := 0

	for _, ch := range os.Args[1] {

		if ch < '0' || ch > '9' {
			return
		}
		n = n*10 + int(ch-'0')
	}

	if n <= 1 {
		return
	}

	fPrime(n)

}

func fPrime(n int) {

	firstN := true

	for i := 2; i*i <= n; i++ {
		for n%i == 0 {
			if !firstN {
				fmt.Print("*")
			}
			firstN = false
			fmt.Print(i)
			n /= i
		}
	}

	if n > 1 {
		if !firstN {
			fmt.Print("*")
		}
		fmt.Print(n)

	}
	fmt.Println()

}
