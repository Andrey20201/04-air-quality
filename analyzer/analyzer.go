package analyzer

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

const (
	MinPM25 = 0.0
	MaxPM25 = 250.0
)

type PM25ValidationError struct {
	Index  int
	Value  float64
	Reason string
}

func (e *PM25ValidationError) Error() string {
	return fmt.Sprintf(
		"некоректне вимірювання PM2.5 на позиції %d (значення %.2f мкг/м³): %s",
		e.Index,
		e.Value,
		e.Reason,
	)
}

const (
	MinCount      = 5
	MaxCount      = 100
	MaxSubjectLen = 100
	MinValue      = 0.0
	MaxValue      = 500.0
)

type CategoryName string

const (
	CategoryLow      CategoryName = "Низька (до 10)"
	CategoryModerate CategoryName = "Помірна (10.1 - 25)"
	CategoryHigh     CategoryName = "Висока (25.1 - 50)"
	CategoryVeryHigh CategoryName = "Дуже висока (понад 50)"
)

type CategoryStat struct {
	Name  CategoryName
	Count int
}

type DuplicateEntry struct {
	Value float64
	Count int
}

type AirInput struct {
	subject string
	count   int
	seed    int64
	hasSeed bool
}

func NewAirInput(subject string, count int, seed int64, hasSeed bool) (AirInput, error) {
	cleaned := strings.TrimSpace(subject)
	if cleaned == "" {
		return AirInput{}, fmt.Errorf("параметр --subject не може бути порожнім")
	}
	if utf8.RuneCountInString(cleaned) > MaxSubjectLen {
		return AirInput{}, fmt.Errorf("параметр --subject занадто довгий (максимум %d символів)", MaxSubjectLen)
	}
	if count < MinCount || count > MaxCount {
		return AirInput{}, fmt.Errorf("параметр --count має бути від %d до %d (отримано %d)", MinCount, MaxCount, count)
	}

	return AirInput{
		subject: cleaned,
		count:   count,
		seed:    seed,
		hasSeed: hasSeed,
	}, nil
}

func (in AirInput) Subject() string { return in.subject }
func (in AirInput) Count() int      { return in.count }
func (in AirInput) Seed() int64     { return in.seed }
func (in AirInput) HasSeed() bool   { return in.hasSeed }

type AirReport struct {
	Subject         string
	Count           int
	Min             float64
	Max             float64
	Sum             float64
	Avg             float64
	Categories      []CategoryStat
	Duplicates      []DuplicateEntry
	HasHighAlert    bool
	FirstHighIndex  int
	FirstHighResult float64
}

func Analyze(input AirInput, values []float64) (AirReport, error) {
	if len(values) < MinCount || len(values) > MaxCount {
		return AirReport{}, fmt.Errorf("некоректна кількість показників: %d (дозволено %d..%d)", len(values), MinCount, MaxCount)
	}
	if input.count > 0 && len(values) != input.count {
		return AirReport{}, fmt.Errorf("очікувалося %d показників, але отримано %d", input.count, len(values))
	}

	for i, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return AirReport{}, &PM25ValidationError{
				Index:  i,
				Value:  v,
				Reason: "значення має бути скінченним числом",
			}
		}
		if v < MinPM25 || v > MaxPM25 {
			return AirReport{}, &PM25ValidationError{
				Index:  i,
				Value:  v,
				Reason: fmt.Sprintf("значення виходить за допустимий діапазон %.0f–%.0f мкг/м³", MinPM25, MaxPM25),
			}
		}
	}

	minVal, maxVal, sum, avg := calcStats(values)
	categories := calcCategories(values)
	duplicates := findDuplicates(values)
	highIdx, highVal, hasHigh := findFirstHigh(values)

	return AirReport{
		Subject:         input.subject,
		Count:           len(values),
		Min:             minVal,
		Max:             maxVal,
		Sum:             sum,
		Avg:             avg,
		Categories:      categories,
		Duplicates:      duplicates,
		HasHighAlert:    hasHigh,
		FirstHighIndex:  highIdx,
		FirstHighResult: highVal,
	}, nil
}

func calcStats(values []float64) (minVal, maxVal, sum, avg float64) {
	minVal = values[0]
	maxVal = values[0]
	for _, v := range values {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}
	avg = sum / float64(len(values))
	return minVal, maxVal, sum, avg
}

func calcCategories(values []float64) []CategoryStat {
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

	return []CategoryStat{
		{Name: CategoryLow, Count: low},
		{Name: CategoryModerate, Count: moderate},
		{Name: CategoryHigh, Count: high},
		{Name: CategoryVeryHigh, Count: veryHigh},
	}
}

func findDuplicates(values []float64) []DuplicateEntry {
	counts := make(map[float64]int, len(values))
	var order []float64

	for _, v := range values {
		if counts[v] == 0 {
			order = append(order, v)
		}
		counts[v]++
	}

	var result []DuplicateEntry
	for _, v := range order {
		if counts[v] > 1 {
			result = append(result, DuplicateEntry{
				Value: v,
				Count: counts[v],
			})
		}
	}
	return result
}

func findFirstHigh(values []float64) (int, float64, bool) {
	for i, v := range values {
		if v >= 50 {
			return i, v, true
		}
	}
	return -1, 0, false
}

func (r AirReport) TotalDuplicateItems() int {
	total := 0
	for _, d := range r.Duplicates {
		total += d.Count - 1
	}
	return total
}
