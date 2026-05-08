package main

import (
	"fmt"
)

func main() {
	input1 := []uint{1, 0, 1, 1, 4}
	fmt.Println(CanJump(input1)) // true

	input2 := []uint{1, 2, 1, 1, 4}
	fmt.Println(CanJump(input2)) // false

	input3 := []uint{0}
	fmt.Println(CanJump(input3)) // true
}

func CanJump(input []uint) bool {
	// Handle special cases
	if len(input) == 0 {
		return false
	}
	if len(input) == 1 {
		return true
	}

	// Iterate through the array and check jumps
	position := 0
	for position < len(input)-1 {
		steps := input[position]
		if steps == 0 {
			return false // We're stuck
		}
		position += int(steps) // Take exact steps
	}

	return position == len(input)-1 // Check if we landed on the last index
}
