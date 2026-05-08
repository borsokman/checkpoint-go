package main

import (
	"fmt"
)

func main() {
	fmt.Print(FromTo(1, 10))
	fmt.Print(FromTo(10, 1))
	fmt.Print(FromTo(10, 10))
	fmt.Print(FromTo(100, 10))
}
func FromTo(from int, to int) string {

	if from > 99 || from < 0 || to > 99 || to < 0 {
		return "Invalid\n"
	}

	result := ""

	if from <= to {
		for i := from; i <= to; i++ {
			if i < 10 {

				result += fmt.Sprintf("0%d", i)

			} else {
				result += fmt.Sprintf("%d", i)
			}
			if i != to {
				result += ", "

			}
		}
	} else if from >= to {
		for i := from; i >= to; i-- {

			if i < 10 {
				result += fmt.Sprintf("0%d", i)
			} else {
				result += fmt.Sprintf("%d", i)
			}

			if i != to {
				result += ", "
			}

		}
	}

	return result + "\n"

}
