package main

import (
	"bytes"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestPromptInput(t *testing.T) {
	t.Run("valid input", func(t *testing.T) {
		var out bytes.Buffer
		count, city, err := promptInput(strings.NewReader("10\nVinnytsia\n"), &out)
		if err != nil {
			t.Fatalf("неочікувана помилка: %v", err)
		}
		if count != 10 {
			t.Errorf("очікували count=10, отримали %d", count)
		}
		if city != "Vinnytsia" {
			t.Errorf("очікували city='Vinnytsia', отримали %q", city)
		}
	})

	t.Run("out of range count", func(t *testing.T) {
		var out bytes.Buffer
		_, _, err := promptInput(strings.NewReader("4\nVinnytsia\n"), &out)
		if err == nil {
			t.Fatal("очікували помилку діапазону для count=4")
		}
	})

	t.Run("empty city", func(t *testing.T) {
		var out bytes.Buffer
		_, _, err := promptInput(strings.NewReader("10\n   \n"), &out)
		if err == nil {
			t.Fatal("очікували помилку для порожньої назви міста")
		}
	})
}

func TestComputeStats(t *testing.T) {
	stats, err := computeStats([]float64{5, 15, 25, 35})
	if err != nil {
		t.Fatalf("неочікувана помилка: %v", err)
	}
	if stats.Min != 5 || stats.Max != 35 || stats.Sum != 80 || math.Abs(stats.Avg-20) > 1e-9 {
		t.Errorf("некоректна статистика: %+v", stats)
	}

	if _, err := computeStats(nil); err == nil {
		t.Error("очікували помилку для порожнього зрізу")
	}
}

func TestCountCategories(t *testing.T) {
	got := countCategories([]float64{10, 10.1, 25, 25.1, 50, 50.1})
	want := CategoryCounts{
		Low:      1,
		Moderate: 2,
		High:     2,
		VeryHigh: 1,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("очікували %+v, отримали %+v", want, got)
	}
}

func TestCountDuplicates(t *testing.T) {
	values := []float64{12.5, 8.0, 12.5, 8.0, 8.0, 20.0}
	loops := countDuplicatesLoops(values)
	byMap := countDuplicatesMap(values)

	if loops != 3 || byMap != 3 {
		t.Errorf("очікували 3 повтори обома способами, отримали loops=%d, map=%d", loops, byMap)
	}
}

func TestFindFirstHighConcentration(t *testing.T) {
	idx, val, found := findFirstHighConcentration([]float64{12.0, 49.9, 50.0, 75.5})
	if !found || idx != 2 || val != 50.0 {
		t.Errorf("очікували індекс 2 і значення 50.0, отримали idx=%d, val=%f, found=%v", idx, val, found)
	}

	if _, _, found := findFirstHighConcentration([]float64{10.0, 20.0, 49.99}); found {
		t.Error("очікували found=false для значень менше 50")
	}
}
