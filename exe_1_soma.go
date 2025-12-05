package main

import ("fmt")

func main() {
	var a, b int
	fmt.Println("Digite dois números inteiros para somar:")
	fmt.Scan(&a, &b)

	soma := a + b
	fmt.Printf("A soma de %d + %d = %d\n", a, b, soma)
}
