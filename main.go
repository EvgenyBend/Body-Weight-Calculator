package main

import (
	"fmt"
	"math"
)

func main() {
	const IMTPower = 2
	var userHeight float64
	var userKg float64
	fmt.Println("____ Калькулятор индекса массы тела______")
	fmt.Print("Введие свой рост в сантиметрах:  ")
	fmt.Scan(&userHeight)
	fmt.Print("Введие свой вес: ")
	fmt.Scan(&userKg)
	IMT := userKg / math.Pow(userHeight/100, IMTPower)
	fmt.Printf("Ваш индекс массы тела: %.0f", IMT)
}
