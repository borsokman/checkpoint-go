package main

import "fmt"

func main() {
	fmt.Println(FindPrevPrime(5))
	fmt.Println(FindPrevPrime(4))
}
func FindPrevPrime(nb int) int {

	if nb < 2 {
		return 0
	}

	for nb >= 2 {
		if IsPrime(nb) {
			return nb
		}
		nb--
	}

	return 0

}

func IsPrime(nb int) bool {
	if nb <= 1 {
		return false
	}

	for i := 2; i*i <= nb; i++ {
		if nb%i == 0 {
			return false

		}
	}

	return true

}
