package dataset

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func validTestDataset() Dataset {
	seed := int64(42)
	capTime := time.Date(2026, 12, 18, 2, 0, 0, 0, time.FixedZone("EET", 2*3600))
	return Dataset{
		SchemaVersion: SchemaVersion,
		Variant:       ExpectedVariant,
		Subject:       "Вінниця",
		Unit:          DefaultUnit,
		Source:        SourceGenerator,
		CapturedAt:    capTime.Format(time.RFC3339),
		Seed:          &seed,
		Values:        []float64{5.0, 15.0, 30.0, 15.0, 75.0},
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dataset.json")

	orig := validTestDataset()
	if err := SaveNewFile(path, orig); err != nil {
		t.Fatalf("SaveNewFile повернув помилку: %v", err)
	}

	// Повторне збереження за тим самим шляхом має бути заборонене.
	if err := SaveNewFile(path, orig); err == nil {
		t.Fatal("очікувалась помилка при спробі перезаписати існуючий JSON-файл")
	}

	loaded, input, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile повернув помилку: %v", err)
	}

	if loaded.SchemaVersion != orig.SchemaVersion ||
		loaded.Variant != orig.Variant ||
		loaded.Subject != orig.Subject ||
		loaded.Unit != orig.Unit ||
		loaded.Source != orig.Source ||
		loaded.CapturedAt != orig.CapturedAt {
		t.Fatalf("метадані не збігаються: got=%+v want=%+v", loaded, orig)
	}
	if loaded.Seed == nil || *loaded.Seed != *orig.Seed {
		t.Fatalf("seed не збігається: got=%v want=%v", loaded.Seed, orig.Seed)
	}
	if len(loaded.Values) != len(orig.Values) {
		t.Fatalf("довжина зрізу не збігається: got=%d want=%d", len(loaded.Values), len(orig.Values))
	}
	for i := range orig.Values {
		if loaded.Values[i] != orig.Values[i] {
			t.Fatalf("елемент [%d] не збігається: got=%v want=%v", i, loaded.Values[i], orig.Values[i])
		}
	}

	_, repOrig, err := orig.ValidateAndAnalyze()
	if err != nil {
		t.Fatalf("аналіз оригіналу не вдався: %v", err)
	}
	_, repLoaded, err := loaded.ValidateAndAnalyze()
	if err != nil {
		t.Fatalf("повторний аналіз завантаженого набору не вдався: %v", err)
	}
	if repOrig.Count != repLoaded.Count ||
		repOrig.Sum != repLoaded.Sum ||
		repOrig.Min != repLoaded.Min ||
		repOrig.Max != repLoaded.Max ||
		repOrig.Avg != repLoaded.Avg ||
		repOrig.TotalDuplicateItems() != repLoaded.TotalDuplicateItems() {
		t.Fatalf("результати повторного аналізу відрізняються: orig=%+v loaded=%+v", repOrig, repLoaded)
	}
	if input.Subject() != "Вінниця" || !input.HasSeed() || input.Seed() != 42 {
		t.Fatalf("некоректний AirInput: %+v", input)
	}
}

func TestReadAndValidateRejections(t *testing.T) {
	baseJSON := `{
  "schemaVersion": 1,
  "variant": 3,
  "subject": "Вінниця",
  "unit": "мкг/м³",
  "source": "generator",
  "capturedAt": "2026-12-18T02:00:00+02:00",
  "seed": 42,
  "values": [5.0, 15.0, 30.0, 15.0, 75.0]
}`

	cases := []struct {
		name string
		raw  string
	}{
		{name: "порожній файл", raw: ""},
		{name: "битий JSON", raw: `{"schemaVersion": 1`},
		{name: "невідоме поле", raw: strings.Replace(baseJSON, `"variant": 3,`, `"variant": 3, "extra": 123,`, 1)},
		{name: "другий JSON-документ", raw: baseJSON + "\n" + baseJSON},
		{name: "сторонній текст після JSON", raw: baseJSON + "\nзайвий текст"},
		{name: "непідтримувана версія схеми", raw: strings.Replace(baseJSON, `"schemaVersion": 1`, `"schemaVersion": 2`, 1)},
		{name: "чужий варіант", raw: strings.Replace(baseJSON, `"variant": 3`, `"variant": 1`, 1)},
		{name: "некоректне походження", raw: strings.Replace(baseJSON, `"source": "generator"`, `"source": "manual"`, 1)},
		{name: "некоректний час RFC3339", raw: strings.Replace(baseJSON, `"2026-12-18T02:00:00+02:00"`, `"18.12.2026"`, 1)},
		{name: "порожній предмет", raw: strings.Replace(baseJSON, `"subject": "Вінниця"`, `"subject": "   "`, 1)},
		{name: "кількість 4 (менше 5)", raw: strings.Replace(baseJSON, `[5.0, 15.0, 30.0, 15.0, 75.0]`, `[5.0, 15.0, 30.0, 75.0]`, 1)},
		{name: "показник поза діапазоном > 500", raw: strings.Replace(baseJSON, `75.0`, `501.0`, 1)},
		{name: "показник поза діапазоном < 0", raw: strings.Replace(baseJSON, `5.0`, `-0.1`, 1)},
		{name: "неправильний тип елемента", raw: strings.Replace(baseJSON, `75.0`, `"75.0"`, 1)},
		{name: "перевищення ліміту 1 МіБ", raw: `{"schemaVersion":1,"variant":3,"subject":"` + strings.Repeat("a", MaxDatasetBytes) + `"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := ReadAndValidate(strings.NewReader(tc.raw))
			if err == nil {
				t.Fatalf("очікувалась помилка для кейсу %q, але отримано nil", tc.name)
			}
		})
	}
}

func TestBoundaryCountsFiveAndHundred(t *testing.T) {
	capTime := time.Date(2026, 12, 18, 2, 0, 0, 0, time.FixedZone("EET", 2*3600))

	vals5 := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	ds5, err := NewFromGenerator("Вінниця", 0, false, vals5, capTime)
	if err != nil {
		t.Fatalf("очікувалось прийняття 5 значень, отримано помилку: %v", err)
	}
	if ds5.Seed != nil {
		t.Fatalf("очікувалось Seed == nil при hasSeed=false")
	}

	vals100 := make([]float64, 100)
	for i := range vals100 {
		vals100[i] = float64(i%50) + 0.5
	}
	if _, err := NewFromGenerator("Вінниця", 0, true, vals100, capTime); err != nil {
		t.Fatalf("очікувалось прийняття 100 значень із seed=0, отримано помилку: %v", err)
	}

	vals101 := append(vals100, 10.0)
	if _, err := NewFromGenerator("Вінниця", 0, true, vals101, capTime); err == nil {
		t.Fatal("очікувалась відмова для 101 значення")
	}

	var buf bytes.Buffer
	buf.WriteString(" ")
	if _, _, err := ReadAndValidate(&buf); err == nil {
		t.Fatal("очікувалась помилка для пробільного потоку без JSON")
	}
}
