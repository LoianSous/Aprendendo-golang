package main

import ("fmt")

func main() {
	var n int
	fmt.Print("Digite um número inteiro: ")
	fmt.Scan(&n)

	if n%2 == 0 {
		fmt.Println("O número é par.")
	} else {
		fmt.Println("O número é ímpar.")
	}

	if n > 0 {
		fmt.Println("O número é positivo.")
	} else if n < 0 {
		fmt.Println("O número é negativo.")
	} else {
		fmt.Println("O número é zero (neutro).")
	}
}
