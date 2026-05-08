package main

import (
	"fmt"
)

func main() {
	fmt.Println(CamelToSnakeCase("HelloWorld"))
	fmt.Println(CamelToSnakeCase("helloWorld"))
	fmt.Println(CamelToSnakeCase("camelCase"))
	fmt.Println(CamelToSnakeCase("CAMELtoSnackCASE"))
	fmt.Println(CamelToSnakeCase("camelToSnakeCase"))
	fmt.Println(CamelToSnakeCase("hey2"))
}
func CamelToSnakeCase(s string) string {

	if s == "" {
		return s
	}

	result := ""
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' && !(s[len(s)-1] >= 'A' && s[len(s)-1] <= 'Z') {
			if i > 0 {
				result += "_"
			}
		}
		result += string(s[i])
	}
	return result
}
