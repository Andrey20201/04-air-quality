package htmlreport

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Andrey20201/04-air-quality/analyzer"
)

const DefaultTemplatePath = "report.tmpl.html"

type SampleRow struct {
	Index int
	Value float64
}

type CategoryRow struct {
	Name  string
	Count int
}

type DuplicateRow struct {
	Value float64
	Count int
}

type ViewModel struct {
	Subject         string
	Mode            string
	Source          string
	Unit            string
	CapturedAt      string
	GeneratedAt     string
	SeedDisplay     string
	Count           int
	Sum             float64
	Min             float64
	Max             float64
	Avg             float64
	HasHighAlert    bool
	FirstHighIndex  int
	FirstHighResult float64
	Categories      []CategoryRow
	HasDuplicates   bool
	TotalDuplicates int
	Duplicates      []DuplicateRow
	Samples         []SampleRow
}

func BuildViewModel(
	mode string,
	source string,
	unit string,
	capturedAt string,
	generatedAt time.Time,
	seed *int64,
	values []float64,
	report analyzer.AirReport,
) ViewModel {
	seedDisplay := "не задано"
	if seed != nil {
		seedDisplay = fmt.Sprintf("%d", *seed)
	}

	cats := make([]CategoryRow, len(report.Categories))
	for i, c := range report.Categories {
		cats[i] = CategoryRow{
			Name:  string(c.Name),
			Count: c.Count,
		}
	}

	dups := make([]DuplicateRow, len(report.Duplicates))
	for i, d := range report.Duplicates {
		dups[i] = DuplicateRow{
			Value: d.Value,
			Count: d.Count,
		}
	}

	samples := make([]SampleRow, len(values))
	for i, v := range values {
		samples[i] = SampleRow{
			Index: i,
			Value: v,
		}
	}

	return ViewModel{
		Subject:         report.Subject,
		Mode:            mode,
		Source:          source,
		Unit:            unit,
		CapturedAt:      capturedAt,
		GeneratedAt:     generatedAt.Format(time.RFC3339),
		SeedDisplay:     seedDisplay,
		Count:           report.Count,
		Sum:             report.Sum,
		Min:             report.Min,
		Max:             report.Max,
		Avg:             report.Avg,
		HasHighAlert:    report.HasHighAlert,
		FirstHighIndex:  report.FirstHighIndex,
		FirstHighResult: report.FirstHighResult,
		Categories:      cats,
		HasDuplicates:   len(dups) > 0,
		TotalDuplicates: report.TotalDuplicateItems(),
		Duplicates:      dups,
		Samples:         samples,
	}
}

func RenderTemplate(tmplSource string, vm ViewModel) ([]byte, error) {
	tmpl, err := template.New("report").Option("missingkey=error").Parse(tmplSource)
	if err != nil {
		return nil, fmt.Errorf("розбір HTML-шаблону: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, vm); err != nil {
		return nil, fmt.Errorf("рендеринг HTML-звіту: %w", err)
	}
	return buf.Bytes(), nil
}

func RenderFromTemplateFile(templatePath string, vm ViewModel) ([]byte, error) {
	if strings.TrimSpace(templatePath) == "" {
		return nil, errors.New("шлях до HTML-шаблону не може бути порожнім")
	}
	cleanPath := filepath.Clean(templatePath)

	raw, err := os.ReadFile(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("читання HTML-шаблону %q: %w", cleanPath, err)
	}
	return RenderTemplate(string(raw), vm)
}

func WriteNewReportFile(outputPath string, htmlBytes []byte) error {
	if strings.TrimSpace(outputPath) == "" {
		return errors.New("шлях до HTML-звіту не може бути порожнім")
	}
	cleanPath := filepath.Clean(outputPath)

	f, err := os.OpenFile(cleanPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("створення HTML-файлу %q: %w", cleanPath, err)
	}

	n, writeErr := f.Write(htmlBytes)
	if writeErr == nil && n != len(htmlBytes) {
		writeErr = io.ErrShortWrite
	}
	closeErr := f.Close()

	if err := errors.Join(writeErr, closeErr); err != nil {
		if remErr := os.Remove(cleanPath); remErr != nil && !errors.Is(remErr, os.ErrNotExist) {
			return fmt.Errorf("запис HTML-файлу %q завершився помилкою (%w), також не вдалося видалити неповний файл (%v)", cleanPath, err, remErr)
		}
		return fmt.Errorf("запис HTML-файлу %q: %w", cleanPath, err)
	}
	return nil
}
