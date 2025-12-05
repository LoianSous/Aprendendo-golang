package main

import ("fmt")

func main() {
	var n int
	fmt.Print("Digite um número inteiro: ")
	fmt.Scan(&n)

	fmt.Printf("Número: %d\n", n)
	fmt.Printf("Antecessor: %d\n", n-1)
	fmt.Printf("Sucessor: %d\n", n+1)
}
