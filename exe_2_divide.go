package main

import ("fmt")

func main() {
	var x, y int
	fmt.Println("Digite dois números inteiros para dividir (x / y):")
	fmt.Scan(&x, &y)

	if y != 0 {
		divisao := x / y
		fmt.Printf("A divisão de %d / %d = %d\n", x, y, divisao)
	} else {
		fmt.Println("Erro: divisão por zero não é permitida.")
	}
}
