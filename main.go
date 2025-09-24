package main

import (
	"fmt"
	"strconv"
)

// countLitCandles cuenta la cantidad de bits en 1 en el número dado
func countLitCandles(ageInSeconds int) int {
	count := 0
	for ageInSeconds > 0 {
		if ageInSeconds&1 == 1 {
			count++
		}
		ageInSeconds >>= 1
	}
	return count
}

func main() {
	var numTests int
	fmt.Scan(&numTests) // Leer número de casos

	for i := 0; i < numTests; i++ {
		var age int
		fmt.Scan(&age) // Leer edad en segundos

		// Convertir el número a binario (string)
		binaryRep := strconv.FormatInt(int64(age), 2)

		// Mostrar la representación binaria
		fmt.Printf("Edad en segundos: %d, en binario: %s\n", age, binaryRep)

		// Calcular y mostrar la cantidad de velas encendidas
		litCandles := countLitCandles(age)
		fmt.Println(litCandles)
	}
}
