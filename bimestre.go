package main

import (
	"fmt"
)

func main() {
	var n, total float32
	var bim int = 1

	for bim <= 4 {
		fmt.Printf("Digite a nota do %vº Bimestre (de 0 a 10): ", bim)
		fmt.Scan(&n)

		// Validação da nota
		for n < 0 || n > 10 {
			fmt.Print("Nota inválida. Digite um valor entre 0 e 10: ")
			fmt.Scan(&n)
		}

		total += n
		bim++
	}

	media := calcularMedia(total)
	fmt.Printf("\nMédia final: %.2f\n", media)
}

// Função que calcula a média
func calcularMedia(total float32) float32 {
	return total / 4
}
