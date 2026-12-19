package dataset

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Andrey20201/04-air-quality/analyzer"
)

const (
	MaxDatasetBytes = 1 << 20 // 1 МіБ = 1048576 байтів
	SchemaVersion   = 1
	ExpectedVariant = 3
	DefaultUnit     = "мкг/м³"
	SourceGenerator = "generator"
)

type Dataset struct {
	SchemaVersion int       `json:"schemaVersion"`
	Variant       int       `json:"variant"`
	Subject       string    `json:"subject"`
	Unit          string    `json:"unit"`
	Source        string    `json:"source"`
	CapturedAt    string    `json:"capturedAt"`
	Seed          *int64    `json:"seed,omitempty"`
	Values        []float64 `json:"values"`
}

func NewFromGenerator(subject string, seed int64, hasSeed bool, values []float64, capturedAt time.Time) (Dataset, error) {
	cleanedSubject := strings.TrimSpace(subject)
	if cleanedSubject == "" {
		return Dataset{}, errors.New("назва об'єкта спостереження не може бути порожньою")
	}
	if capturedAt.IsZero() {
		return Dataset{}, errors.New("час отримання набору має бути заданим")
	}
	for i, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return Dataset{}, fmt.Errorf("показник [%d] не є скінченним числом", i)
		}
	}

	copiedValues := make([]float64, len(values))
	copy(copiedValues, values)

	var seedPtr *int64
	if hasSeed {
		s := seed
		seedPtr = &s
	}

	ds := Dataset{
		SchemaVersion: SchemaVersion,
		Variant:       ExpectedVariant,
		Subject:       cleanedSubject,
		Unit:          DefaultUnit,
		Source:        SourceGenerator,
		CapturedAt:    capturedAt.Format(time.RFC3339),
		Seed:          seedPtr,
		Values:        copiedValues,
	}

	if _, _, err := ds.ValidateAndAnalyze(); err != nil {
		return Dataset{}, err
	}
	return ds, nil
}

func ReadAndValidate(r io.Reader) (Dataset, analyzer.AirInput, error) {
	if r == nil {
		return Dataset{}, analyzer.AirInput{}, errors.New("порожнє джерело даних (nil reader)")
	}

	raw, err := io.ReadAll(io.LimitReader(r, MaxDatasetBytes+1))
	if err != nil {
		return Dataset{}, analyzer.AirInput{}, fmt.Errorf("читання JSON-набору: %w", err)
	}
	if len(raw) > MaxDatasetBytes {
		return Dataset{}, analyzer.AirInput{}, fmt.Errorf("файл перевищує максимально дозволений розмір %d байтів (1 МіБ)", MaxDatasetBytes)
	}

	var ds Dataset
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()

	if err := dec.Decode(&ds); err != nil {
		return Dataset{}, analyzer.AirInput{}, fmt.Errorf("декодування JSON-набору: %w", err)
	}

	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Dataset{}, analyzer.AirInput{}, errors.New("після JSON-документа дозволено лише пробіли; другий документ або сторонній текст заборонено")
	}

	input, _, err := ds.ValidateAndAnalyze()
	if err != nil {
		return Dataset{}, analyzer.AirInput{}, err
	}
	return ds, input, nil
}

func (d Dataset) ValidateAndAnalyze() (analyzer.AirInput, analyzer.AirReport, error) {
	if d.SchemaVersion != SchemaVersion {
		return analyzer.AirInput{}, analyzer.AirReport{}, fmt.Errorf("непідтримувана версія схеми JSON: %d (очікується %d)", d.SchemaVersion, SchemaVersion)
	}
	if d.Variant != ExpectedVariant {
		return analyzer.AirInput{}, analyzer.AirReport{}, fmt.Errorf("невідповідний варіант у JSON: %d (очікується %d)", d.Variant, ExpectedVariant)
	}
	if d.Source != SourceGenerator {
		return analyzer.AirInput{}, analyzer.AirReport{}, fmt.Errorf("некоректне походження набору: %q (очікується %q)", d.Source, SourceGenerator)
	}
	if strings.TrimSpace(d.Unit) == "" {
		return analyzer.AirInput{}, analyzer.AirReport{}, errors.New("у JSON відсутні одиниці вимірювання")
	}
	if strings.TrimSpace(d.CapturedAt) == "" {
		return analyzer.AirInput{}, analyzer.AirReport{}, errors.New("у JSON відсутній час отримання набору")
	}
	parsedTime, err := time.Parse(time.RFC3339, d.CapturedAt)
	if err != nil {
		return analyzer.AirInput{}, analyzer.AirReport{}, fmt.Errorf("час отримання має відповідати формату RFC 3339: %w", err)
	}
	_ = parsedTime

	if len(d.Values) == 0 {
		return analyzer.AirInput{}, analyzer.AirReport{}, errors.New("у JSON відсутні вимірювання (values)")
	}
	for i, v := range d.Values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return analyzer.AirInput{}, analyzer.AirReport{}, fmt.Errorf("показник [%d] у JSON не є скінченним числом", i)
		}
	}

	var seedVal int64
	hasSeed := false
	if d.Seed != nil {
		seedVal = *d.Seed
		hasSeed = true
	}

	input, err := analyzer.NewAirInput(d.Subject, len(d.Values), seedVal, hasSeed)
	if err != nil {
		return analyzer.AirInput{}, analyzer.AirReport{}, err
	}

	report, err := analyzer.Analyze(input, d.Values)
	if err != nil {
		return analyzer.AirInput{}, analyzer.AirReport{}, err
	}

	return input, report, nil
}

func SaveNewFile(path string, ds Dataset) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("шлях до файлу збереження не може бути порожнім")
	}
	cleanPath := filepath.Clean(path)

	payload, err := json.MarshalIndent(ds, "", "  ")
	if err != nil {
		return fmt.Errorf("серіалізація JSON: %w", err)
	}
	payload = append(payload, '\n')

	f, err := os.OpenFile(cleanPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("створення файлу %q: %w", cleanPath, err)
	}

	n, writeErr := f.Write(payload)
	if writeErr == nil && n != len(payload) {
		writeErr = io.ErrShortWrite
	}
	closeErr := f.Close()

	if err := errors.Join(writeErr, closeErr); err != nil {
		if remErr := os.Remove(cleanPath); remErr != nil && !errors.Is(remErr, os.ErrNotExist) {
			return fmt.Errorf("запис файлу %q завершився помилкою (%w), також не вдалося видалити неповний файл (%v)", cleanPath, err, remErr)
		}
		return fmt.Errorf("запис файлу %q: %w", cleanPath, err)
	}
	return nil
}

func LoadFile(path string) (Dataset, analyzer.AirInput, error) {
	if strings.TrimSpace(path) == "" {
		return Dataset{}, analyzer.AirInput{}, errors.New("шлях до вхідного JSON-файлу не може бути порожнім")
	}
	cleanPath := filepath.Clean(path)

	f, err := os.Open(cleanPath)
	if err != nil {
		return Dataset{}, analyzer.AirInput{}, fmt.Errorf("відкриття файлу %q: %w", cleanPath, err)
	}

	ds, input, readErr := ReadAndValidate(f)
	closeErr := f.Close()

	if readErr != nil {
		return Dataset{}, analyzer.AirInput{}, readErr
	}
	if closeErr != nil {
		return Dataset{}, analyzer.AirInput{}, fmt.Errorf("закриття файлу %q: %w", cleanPath, closeErr)
	}
	return ds, input, nil
}
func ReadBytesAndValidate(path string) ([]byte, Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, Dataset{}, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, Dataset{}, err
	}
	if info.Size() > MaxDatasetBytes {
		return nil, Dataset{}, fmt.Errorf("dataset file exceeds %d bytes limit", MaxDatasetBytes)
	}

	raw, err := io.ReadAll(io.LimitReader(f, MaxDatasetBytes+1))
	if err != nil {
		return nil, Dataset{}, err
	}
	if len(raw) > MaxDatasetBytes {
		return nil, Dataset{}, fmt.Errorf("dataset file exceeds %d bytes limit", MaxDatasetBytes)
	}

	ds, _, err := ReadAndValidate(bytes.NewReader(raw))
	if err != nil {
		return nil, Dataset{}, err
	}

	out := make([]byte, len(raw))
	copy(out, raw)
	return out, ds, nil
}

func SaveRawNewFile(path string, data []byte) error {
	if len(data) > MaxDatasetBytes {
		return fmt.Errorf("dataset payload exceeds %d bytes limit", MaxDatasetBytes)
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}

	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return err
	}

	return f.Close()
}
