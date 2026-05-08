package main

import (
	"fmt"
)

func main() {
	fmt.Println(Itoa(12345))
	fmt.Println(Itoa(0))
	fmt.Println(Itoa(-1234))
	fmt.Println(Itoa(987654321))
}
func Itoa(n int) string {

	if n == 0 {
		return "0"
	}

	isNegative := false

	if n < 0 {

		isNegative = true
		n = -n
	}

	result := []byte{}

	for n > 0 {

		number := n % 10

		result = append(result, byte(number+'0'))

		n /= 10

	}

	if isNegative {
		result = append(result, '-')
	}

	Reverse(result)

	if isNegative {
		result = append([]byte{'-'}, result...)
	}

	return string(result)
}

func Reverse(b []byte) {

	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {

		b[i], b[j] = b[j], b[i]

	}
}
