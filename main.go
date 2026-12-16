package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/airquality"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	var count int
	fmt.Print("Скільки показників згенерувати (від 5 до 100)? ")
	if _, err := fmt.Scan(&count); err != nil || count < 5 || count > 100 {
		fmt.Println("Помилка! Число має бути від 5 до 100.")
		return
	}
	_, _ = reader.ReadString('\n')

	fmt.Print("Введи назву міста (наприклад, Vinnytsia): ")
	city, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Помилка читання назви міста:", err)
		return
	}
	city = strings.TrimSpace(city)
	if city == "" {
		fmt.Println("Помилка! Назва міста не може бути порожньою.")
		return
	}

	values, err := airquality.Generate(count, city)
	if err != nil {
		fmt.Println("Фабрика повернула помилку:", err)
		return
	}

	fmt.Println("Ось отримані дані (мкг/м³):")
	fmt.Println(values)

	printStats(values)
	printCategories(values)
	printDuplicates(values)
	checkSeedGenerator(city)
	findFirstHighConcentration(values)
}

func printStats(values []float64) {
	minVal, maxVal := values[0], values[0]
	var sum float64

	for _, v := range values {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}

	avg := sum / float64(len(values))

	fmt.Println("\n--- Статистика ---")
	fmt.Println("Мінімальна концентрація:", minVal)
	fmt.Println("Максимальна концентрація:", maxVal)
	fmt.Println("Сума всіх показників:", sum)
	fmt.Println("Середня концентрація:", avg)
}

func printCategories(values []float64) {
	var low, moderate, high, veryHigh int

	for _, v := range values {
		switch {
		case v <= 10:
			low++
		case v <= 25:
			moderate++
		case v <= 50:
			high++
		default:
			veryHigh++
		}
	}

	fmt.Println("\n--- Частота категорій ---")
	fmt.Println("Низька (до 10):", low)
	fmt.Println("Помірна (10.1 - 25):", moderate)
	fmt.Println("Висока (25.1 - 50):", high)
	fmt.Println("Дуже висока (понад 50):", veryHigh)
}

func printDuplicates(values []float64) {
	var dupLoops int
	for i := 0; i < len(values); i++ {
		for j := 0; j < i; j++ {
			if values[i] == values[j] {
				dupLoops++
				break
			}
		}
	}

	var dupMap int
	seen := make(map[float64]bool, len(values))
	for _, v := range values {
		if seen[v] {
			dupMap++
		}
		seen[v] = true
	}

	fmt.Println("\n--- Пошук повторів ---")
	fmt.Println("Знайдено повторів (вкладені цикли O(n^2)):", dupLoops)
	fmt.Println("Знайдено повторів (через map O(n)):", dupMap)
}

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
func findFirstHighConcentration(values []float64) {
	fmt.Println("\n--- Пошук першого вимірювання >= 50 ---")
	for i, v := range values {
		if v >= 50 {
			fmt.Printf("Перше вимірювання >= 50: індекс %d, значення %f\n", i, v)
			return
		}
	}
	fmt.Println("Помилка усі вимірювання менше 50.")
}
