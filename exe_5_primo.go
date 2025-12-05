package main

import (
	"fmt"
)

func main() {
	var n int
	fmt.Print("Digite um número inteiro: ")
	fmt.Scan(&n)

	if n <= 1 {
		fmt.Printf("%d não é primo.\n", n)
		return
	}

	primo := true
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			primo = false
			break
		}
	}

	if primo {
		fmt.Printf("%d é primo.\n", n)
	} else {
		fmt.Printf("%d não é primo.\n", n)
	}
}
