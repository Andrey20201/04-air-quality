package main

import "fmt"

type AirStats struct {
	Min float64
	Max float64
	Sum float64
	Avg float64
}

type CategoryCounts struct {
	Low      int
	Moderate int
	High     int
	VeryHigh int
}

func computeStats(values []float64) (AirStats, error) {
	if len(values) == 0 {
		return AirStats{}, fmt.Errorf("зріз показників порожній")
	}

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

	return AirStats{
		Min: minVal,
		Max: maxVal,
		Sum: sum,
		Avg: sum / float64(len(values)),
	}, nil
}

func printStats(values []float64) {
	stats, err := computeStats(values)
	if err != nil {
		fmt.Println("\n--- Статистика ---")
		fmt.Println("Помилка обчислення статистики:", err)
		return
	}

	fmt.Println("\n--- Статистика ---")
	fmt.Println("Мінімальна концентрація:", stats.Min)
	fmt.Println("Максимальна концентрація:", stats.Max)
	fmt.Println("Сума всіх показників:", stats.Sum)
	fmt.Println("Середня концентрація:", stats.Avg)
}

func countCategories(values []float64) CategoryCounts {
	var counts CategoryCounts

	for _, v := range values {
		switch {
		case v <= 10:
			counts.Low++
		case v <= 25:
			counts.Moderate++
		case v <= 50:
			counts.High++
		default:
			counts.VeryHigh++
		}
	}

	return counts
}

func printCategories(values []float64) {
	counts := countCategories(values)

	fmt.Println("\n--- Частота категорій ---")
	fmt.Println("Низька (до 10):", counts.Low)
	fmt.Println("Помірна (10.1 - 25):", counts.Moderate)
	fmt.Println("Висока (25.1 - 50):", counts.High)
	fmt.Println("Дуже висока (понад 50):", counts.VeryHigh)
}

func countDuplicatesLoops(values []float64) int {
	var dupLoops int
	for i := 0; i < len(values); i++ {
		for j := 0; j < i; j++ {
			if values[i] == values[j] {
				dupLoops++
				break
			}
		}
	}
	return dupLoops
}

func countDuplicatesMap(values []float64) int {
	var dupMap int
	seen := make(map[float64]bool, len(values))
	for _, v := range values {
		if seen[v] {
			dupMap++
		}
		seen[v] = true
	}
	return dupMap
}

func printDuplicates(values []float64) {
	dupLoops := countDuplicatesLoops(values)
	dupMap := countDuplicatesMap(values)

	fmt.Println("\n--- Пошук повторів ---")
	fmt.Println("Знайдено повторів (вкладені цикли O(n^2)):", dupLoops)
	fmt.Println("Знайдено повторів (через map O(n)):", dupMap)
}

func findFirstHighConcentration(values []float64) (int, float64, bool) {
	for i, v := range values {
		if v >= 50 {
			return i, v, true
		}
	}
	return -1, 0, false
}

func printFirstHighConcentration(values []float64) {
	fmt.Println("\n--- Пошук першого вимірювання >= 50 ---")
	idx, val, found := findFirstHighConcentration(values)
	if !found {
		fmt.Println("Помилка усі вимірювання менше 50.")
		return
	}
	fmt.Printf("Перше вимірювання >= 50: індекс %d, значення %f\n", idx, val)
}
