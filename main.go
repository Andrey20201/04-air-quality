package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/airquality"
)

const (
	minCount = 5
	maxCount = 100
)

func main() {
	count, city, err := promptInput(os.Stdin, os.Stdout)
	if err != nil {
		fmt.Println(err)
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
	printFirstHighConcentration(values)
}

func promptInput(r io.Reader, w io.Writer) (int, string, error) {
	reader := bufio.NewReader(r)

	var count int
	fmt.Fprintf(w, "Скільки показників згенерувати (від %d до %d)? ", minCount, maxCount)
	if _, err := fmt.Fscan(reader, &count); err != nil {
		return 0, "", fmt.Errorf("Помилка! Число має бути від %d до %d.", minCount, maxCount)
	}
	if _, err := reader.ReadString('\n'); err != nil && err != io.EOF {
		return 0, "", fmt.Errorf("Помилка читання залишку рядка: %w", err)
	}
	if count < minCount || count > maxCount {
		return 0, "", fmt.Errorf("Помилка! Число має бути від %d до %d.", minCount, maxCount)
	}

	fmt.Fprint(w, "Введи назву міста (наприклад, Vinnytsia): ")
	city, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return 0, "", fmt.Errorf("Помилка читання назви міста: %w", err)
	}

	city = strings.TrimSpace(city)
	if city == "" {
		return 0, "", fmt.Errorf("Помилка! Назва міста не може бути порожньою.")
	}

	return count, city, nil
}
