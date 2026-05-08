package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) != 2 {
		fmt.Println(0)
		return
	}

	n := 0
	for _, ch := range os.Args[1] {
		if ch < '0' || ch > '9' {
			fmt.Println(0)
			return
		}
		n = n*10 + int(ch-'0')
	}

	fmt.Println(AddPrimeSum(n))

}

func AddPrimeSum(n int) int {

	if n <= 0 {
		return 0
	}

	sum := 0

	for i := 2; i <= n; i++ {
		if IsPrime(i) {
			sum += i
		}

	}

	return sum

}

func IsPrime(n int) bool {

	if n < 2 {
		return false
	}

	for i := 2; i*i <= n; i++ {

		if n%i == 0 {
			return false
		}

	}

	return true

}
