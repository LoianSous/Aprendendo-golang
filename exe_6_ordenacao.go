package main

import ("fmt")

func main() {
	var n int
	fmt.Print("Digite a quantidade de números da sequência: ")
	fmt.Scan(&n)

	seq := make([]int, n)
	fmt.Println("Digite os números:")

	for i := 0; i < n; i++ {
		fmt.Scan(&seq[i])
	}

	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if seq[j] > seq[j+1] {
				seq[j], seq[j+1] = seq[j+1], seq[j]
			}
		}
	}

	fmt.Println("Sequência ordenada:", seq)
}
