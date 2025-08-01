package main
import "fmt"

func main() {

	var altura, base, area float32

	fmt.Print("Valor da base do triangulo: ")
	fmt.Scan(&base)

	fmt.Print("Valor da altura do triangulo: ")
	fmt.Scan(&altura)

	area = (base * altura) / 2

	fmt.Printf("A área do triangulo é: %v", area)
}