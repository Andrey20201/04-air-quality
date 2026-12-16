package main

import (
	"fmt"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/airquality"
)

func checkSeedGenerator(city string) {
	const testCount = 5

	seed1A, _ := airquality.GenerateWithSeed(testCount, city, 1)
	seed1B, _ := airquality.GenerateWithSeed(testCount, city, 1)
	seed2, _ := airquality.GenerateWithSeed(testCount, city, 2)

	fmt.Println("\n--- Перевірка генератора (GenerateWithSeed) ---")
	fmt.Println("Зріз 1 (seed = 1):", seed1A)
	fmt.Println("Зріз 2 (seed = 1):", seed1B)
	fmt.Println("Зріз 3 (seed = 2):", seed2)
}
