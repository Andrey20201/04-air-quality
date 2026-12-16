package analyzer

import (
	"math"
	"testing"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestNewAirInput(t *testing.T) {
	tests := []struct {
		name      string
		subject   string
		count     int
		seed      int64
		hasSeed   bool
		wantErr   bool
		wantSubj  string
		wantCount int
	}{
		{
			name:      "коректні вхідні дані з обрізанням пробілів",
			subject:   "  Vinnytsia  ",
			count:     5,
			seed:      42,
			hasSeed:   true,
			wantErr:   false,
			wantSubj:  "Vinnytsia",
			wantCount: 5,
		},
		{
			name:      "граничне значення count = 100",
			subject:   "Kyiv",
			count:     100,
			wantErr:   false,
			wantSubj:  "Kyiv",
			wantCount: 100,
		},
		{
			name:    "порожній subject після TrimSpace",
			subject: "   ",
			count:   10,
			wantErr: true,
		},
		{
			name:    "count менше мінімуму (4)",
			subject: "Lviv",
			count:   4,
			wantErr: true,
		},
		{
			name:    "count більше максимуму (101)",
			subject: "Lviv",
			count:   101,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewAirInput(tc.subject, tc.count, tc.seed, tc.hasSeed)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("очікувалась помилка, але отримано nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("неочікувана помилка: %v", err)
			}
			if got.Subject() != tc.wantSubj {
				t.Errorf("Subject = %q, очікувалось %q", got.Subject(), tc.wantSubj)
			}
			if got.Count() != tc.wantCount {
				t.Errorf("Count = %d, очікувалось %d", got.Count(), tc.wantCount)
			}
		})
	}
}

func TestAnalyzeTableDriven(t *testing.T) {
	validInput, err := NewAirInput("Vinnytsia", 5, 0, false)
	if err != nil {
		t.Fatalf("помилка підготовки вхідних даних: %v", err)
	}

	// Ручний розрахунок для [5.0, 15.0, 30.0, 15.0, 75.0]:
	// Count = 5, Min = 5.0, Max = 75.0, Sum = 140.0, Avg = 28.0
	// Категорії: Low (<=10): 1 (5.0), Moderate (10.1..25): 2 (15.0, 15.0),
	// High (25.1..50): 1 (30.0), VeryHigh (>50): 1 (75.0)
	// Повтори: 15.0 зустрічається 2 рази (1 зайвий повтор)
	// Перше >= 50: індекс 4, значення 75.0
	tests := []struct {
		name         string
		input        AirInput
		values       []float64
		wantErr      bool
		wantMin      float64
		wantMax      float64
		wantSum      float64
		wantAvg      float64
		wantCats     []int
		wantDupCount int
		wantHigh     bool
		wantHighIdx  int
		wantHighVal  float64
	}{
		{
			name:         "коректний статичний набір з повтором",
			input:        validInput,
			values:       []float64{5.0, 15.0, 30.0, 15.0, 75.0},
			wantErr:      false,
			wantMin:      5.0,
			wantMax:      75.0,
			wantSum:      140.0,
			wantAvg:      28.0,
			wantCats:     []int{1, 2, 1, 1},
			wantDupCount: 1,
			wantHigh:     true,
			wantHighIdx:  4,
			wantHighVal:  75.0,
		},
		{
			name:         "граничні значення категорій і набір без повторів",
			input:        validInput,
			values:       []float64{10.0, 25.0, 50.0, 50.1, 0.0},
			wantErr:      false,
			wantMin:      0.0,
			wantMax:      50.1,
			wantSum:      135.1,
			wantAvg:      27.02,
			wantCats:     []int{2, 1, 1, 1},
			wantDupCount: 0,
			wantHigh:     true,
			wantHighIdx:  2,
			wantHighVal:  50.0,
		},
		{
			name:    "недостатня кількість значень (менше 5)",
			input:   validInput,
			values:  []float64{10.0, 20.0, 30.0},
			wantErr: true,
		},
		{
			name:    "значення поза предметним діапазоном",
			input:   validInput,
			values:  []float64{10.0, -1.0, 20.0, 30.0, 40.0},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Analyze(tc.input, tc.values)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("очікувалась помилка, але отримано nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("неочікувана помилка: %v", err)
			}

			const eps = 1e-6
			if !almostEqual(got.Min, tc.wantMin, eps) {
				t.Errorf("Min = %v, очікувалось %v", got.Min, tc.wantMin)
			}
			if !almostEqual(got.Max, tc.wantMax, eps) {
				t.Errorf("Max = %v, очікувалось %v", got.Max, tc.wantMax)
			}
			if !almostEqual(got.Sum, tc.wantSum, eps) {
				t.Errorf("Sum = %v, очікувалось %v", got.Sum, tc.wantSum)
			}
			if !almostEqual(got.Avg, tc.wantAvg, eps) {
				t.Errorf("Avg = %v, очікувалось %v", got.Avg, tc.wantAvg)
			}

			for i, wantC := range tc.wantCats {
				if got.Categories[i].Count != wantC {
					t.Errorf("Category[%d] (%s) = %d, очікувалось %d", i, got.Categories[i].Name, got.Categories[i].Count, wantC)
				}
			}

			if got.TotalDuplicateItems() != tc.wantDupCount {
				t.Errorf("TotalDuplicateItems = %d, очікувалось %d", got.TotalDuplicateItems(), tc.wantDupCount)
			}

			if got.HasHighAlert != tc.wantHigh || got.FirstHighIndex != tc.wantHighIdx || !almostEqual(got.FirstHighResult, tc.wantHighVal, eps) {
				t.Errorf("HighAlert = (%v, %d, %v), очікувалось (%v, %d, %v)",
					got.HasHighAlert, got.FirstHighIndex, got.FirstHighResult,
					tc.wantHigh, tc.wantHighIdx, tc.wantHighVal)
			}
		})
	}
}
