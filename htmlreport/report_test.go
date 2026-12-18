package htmlreport

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Andrey20201/04-air-quality/analyzer"
)

func TestRenderTemplateAndEscaping(t *testing.T) {
	input, err := analyzer.NewAirInput(`<b>Тест</b> & "дані" <script>document.title='НЕБЕЗПЕЧНО'</script>`, 5, 7, true)
	if err != nil {
		t.Fatalf("NewAirInput: %v", err)
	}
	// Усі значення < 10 (категорія "Низька (до 10)"), повторів немає, категорії з >10/25/50 мають 0.
	values := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	rep, err := analyzer.Analyze(input, values)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}

	capAt := "2026-12-18T02:00:00+02:00"
	genAt := time.Date(2026, 12, 18, 2, 5, 0, 0, time.FixedZone("EET", 2*3600))
	seed := int64(7)
	vm := BuildViewModel("offline", "generator", "мкг/м³", capAt, genAt, &seed, values, rep)

	tmplPath := filepath.Join("..", DefaultTemplatePath)
	rawTmpl, err := os.ReadFile(tmplPath)
	if err != nil {
		t.Fatalf("читання шаблону: %v", err)
	}

	htmlBytes, err := RenderTemplate(string(rawTmpl), vm)
	if err != nil {
		t.Fatalf("RenderTemplate: %v", err)
	}
	htmlStr := string(htmlBytes)

	if strings.Contains(htmlStr, `<script>document.title='НЕБЕЗПЕЧНО'</script>`) {
		t.Fatal("недовірений скрипт потрапив у HTML без екранування")
	}
	if !strings.Contains(htmlStr, `document.title=&#39;НЕБЕЗПЕЧНО&#39;`) && !strings.Contains(htmlStr, `НЕБЕЗПЕЧНО`) {
		t.Fatal("очікувалось екрановане представлення тестового рядка у звіті")
	}
	if strings.Contains(htmlStr, `<b>Тест</b>`) {
		t.Fatal("HTML-теги у предметному тексті не повинні ставати розміткою")
	}
	if !strings.Contains(htmlStr, "Повторюваних значень у наборі не виявлено.") {
		t.Fatal("очікувалось явне повідомлення про відсутність повторів")
	}
	capEscaped := strings.ReplaceAll(capAt, "+", "&#43;")
	genStr := genAt.Format(time.RFC3339)
	genEscaped := strings.ReplaceAll(genStr, "+", "&#43;")
	if (!strings.Contains(htmlStr, capAt) && !strings.Contains(htmlStr, capEscaped)) || (!strings.Contains(htmlStr, genStr) && !strings.Contains(htmlStr, genEscaped)) {
		t.Fatal("у звіті мають бути присутні обидва часи: отримання набору та створення звіту")
	}
}

func TestWriteNewReportFileProtection(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "report.html")

	if err := WriteNewReportFile(outPath, []byte("<html>перший</html>")); err != nil {
		t.Fatalf("перший запис: %v", err)
	}
	if err := WriteNewReportFile(outPath, []byte("<html>новий</html>")); err == nil {
		t.Fatal("очікувалась відмова при спробі перезаписати існуючий HTML-файл")
	}

	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("читання існуючого файлу: %v", err)
	}
	if string(got) != "<html>перший</html>" {
		t.Fatalf("існуючий HTML-файл було змінено: %q", string(got))
	}

	var buf bytes.Buffer
	if _, err := RenderTemplate("{{.MissingField}}", ViewModel{}); err == nil {
		t.Fatal("очікувалась помилка при зверненні до невідомого поля шаблону")
	}
	_ = buf
}
