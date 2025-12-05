package main

import (
	"fmt"
	"sort"
)

func SortCharsAsc(s string) string {
	runes := []rune(s)
	sort.Slice(runes, func(i, j int) bool {
		return runes[i] < runes[j]
	})
	return string(runes)
}

func main() {
	var input string
	fmt.Println("Digite vários caracteres:")
	fmt.Scan(&input) 

	ordenado := SortCharsAsc(input)
	fmt.Println("Ordenado:", ordenado)
}
