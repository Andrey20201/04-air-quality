package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Andrey20201/04-air-quality/analyzer"
	"github.com/Andrey20201/04-air-quality/dataset"
	"github.com/Andrey20201/04-air-quality/htmlreport"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/airquality"
)

const (
	appName     = "04-air-quality"
	appVersion  = "1.1.0"
	variantInfo = "Варіант 3 — концентрація PM2.5 (мкг/м³)"
)

type generatorFunc func(count int, subject string) ([]float64, error)
type seededGeneratorFunc func(count int, subject string, seed int64) ([]float64, error)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	return runWithDeps(
		args,
		stdout,
		stderr,
		time.Now,
		airquality.Generate,
		airquality.GenerateWithSeed,
	)
}

func runWithDeps(
	args []string,
	stdout, stderr io.Writer,
	nowFn func() time.Time,
	genFn generatorFunc,
	genSeedFn seededGeneratorFunc,
) int {
	if len(args) == 0 {
		printHelp(stdout)
		return 0
	}

	switch args[0] {
	case "help", "-h", "--help":
		printHelp(stdout)
		return 0
	case "version":
		fmt.Fprintf(stdout, "%s версія %s (%s)\n", appName, appVersion, variantInfo)
		return 0
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr, nowFn, genFn, genSeedFn)
	case "copy-checked":
		return runCopyChecked(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\nВикористайте '%s help' для довідки.\n", args[0], appName)
		return 2
	}
}

func hasFlag(args []string, name string) bool {
	target := "--" + name
	shortTarget := "-" + name
	for _, arg := range args {
		if arg == target || arg == shortTarget {
			return true
		}
		if strings.HasPrefix(arg, target+"=") || strings.HasPrefix(arg, shortTarget+"=") {
			return true
		}
	}
	return false
}

func runAnalyze(
	args []string,
	stdout, stderr io.Writer,
	nowFn func() time.Time,
	genFn generatorFunc,
	genSeedFn seededGeneratorFunc,
) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	mode := fs.String("mode", "online", "режим роботи: online або offline")
	count := fs.Int("count", 0, "кількість вимірювань (5..100, лише для online)")
	subject := fs.String("subject", "", "назва об'єкта спостереження (1..100 символів, лише для online)")
	seed := fs.Int64("seed", 0, "необов'язковий seed для генератора (лише для online)")
	savePath := fs.String("save", "", "шлях до нового JSON-файлу для збереження набору (лише для online)")
	inputPath := fs.String("input", "dataset.json", "шлях до JSON-файлу для офлайн-аналізу (лише для offline)")
	reportPath := fs.String("report", "", "шлях до нового HTML-звіту (перезапис заборонено)")
	templatePath := fs.String("template", htmlreport.DefaultTemplatePath, "шлях до довіреного HTML-шаблону")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "Помилка: зайві позиційні аргументи: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}

	seenCount := hasFlag(args, "count")
	seenSubject := hasFlag(args, "subject")
	seenSeed := hasFlag(args, "seed")
	seenSave := hasFlag(args, "save")
	seenInput := hasFlag(args, "input")
	seenReport := hasFlag(args, "report")
	seenTemplate := hasFlag(args, "template")

	if seenSave && strings.TrimSpace(*savePath) == "" {
		fmt.Fprintln(stderr, "Помилка: параметр --save не може бути порожнім.")
		return 2
	}
	if seenInput && strings.TrimSpace(*inputPath) == "" {
		fmt.Fprintln(stderr, "Помилка: параметр --input не може бути порожнім.")
		return 2
	}
	if seenReport && strings.TrimSpace(*reportPath) == "" {
		fmt.Fprintln(stderr, "Помилка: параметр --report не може бути порожнім.")
		return 2
	}
	if seenTemplate && strings.TrimSpace(*templatePath) == "" {
		fmt.Fprintln(stderr, "Помилка: параметр --template не може бути порожнім.")
		return 2
	}

	cleanSave := ""
	if seenSave {
		cleanSave = filepath.Clean(*savePath)
	}
	cleanReport := ""
	if seenReport {
		cleanReport = filepath.Clean(*reportPath)
	}
	if seenSave && seenReport && cleanSave == cleanReport {
		fmt.Fprintln(stderr, "Помилка: шляхи --save та --report не можуть збігатися.")
		return 2
	}

	var (
		ds          dataset.Dataset
		input       analyzer.AirInput
		report      analyzer.AirReport
		currentMode string
	)

	switch *mode {
	case "online":
		currentMode = "online"
		if seenInput {
			fmt.Fprintln(stderr, "Помилка: прапорець --input заборонений у режимі online.")
			return 2
		}
		if !seenCount {
			fmt.Fprintln(stderr, "Помилка: у режимі online обов'язковий прапорець --count.")
			return 2
		}
		if !seenSubject {
			fmt.Fprintln(stderr, "Помилка: у режимі online обов'язковий прапорець --subject.")
			return 2
		}

		var err error
		input, err = analyzer.NewAirInput(*subject, *count, *seed, seenSeed)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка аргументів: %v\n", err)
			return 2
		}

		var values []float64
		if seenSeed {
			if genSeedFn == nil {
				fmt.Fprintln(stderr, "Помилка генератора: функція генерації з seed недоступна.")
				return 1
			}
			values, err = genSeedFn(input.Count(), input.Subject(), input.Seed())
		} else {
			if genFn == nil {
				fmt.Fprintln(stderr, "Помилка генератора: функція генерації недоступна.")
				return 1
			}
			values, err = genFn(input.Count(), input.Subject())
		}
		if err != nil {
			fmt.Fprintf(stderr, "Помилка генератора даних: %v\n", err)
			return 1
		}

		capturedAt := nowFn().UTC()
		ds, err = dataset.NewFromGenerator(input.Subject(), input.Seed(), input.HasSeed(), values, capturedAt)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка даних: %v\n", err)
			return 1
		}

		_, report, err = ds.ValidateAndAnalyze()
		if err != nil {
			fmt.Fprintf(stderr, "Помилка аналізу даних: %v\n", err)
			return 1
		}

	case "offline":
		currentMode = "offline"
		if seenCount || seenSubject || seenSeed || seenSave {
			fmt.Fprintln(stderr, "Помилка: у режимі offline заборонені прапорці --count, --subject, --seed та --save.")
			return 2
		}

		var err error
		ds, input, err = dataset.LoadFile(*inputPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка завантаження/валідації JSON: %v\n", err)
			return 1
		}

		_, report, err = ds.ValidateAndAnalyze()
		if err != nil {
			fmt.Fprintf(stderr, "Помилка аналізу даних: %v\n", err)
			return 1
		}

	default:
		fmt.Fprintf(stderr, "Помилка: невідомий режим %q (очікується online або offline).\n", *mode)
		return 2
	}

	var htmlBytes []byte
	if seenReport {
		vm := htmlreport.BuildViewModel(
			currentMode,
			ds.Source,
			ds.Unit,
			ds.CapturedAt,
			nowFn().UTC(),
			ds.Seed,
			ds.Values,
			report,
		)
		var err error
		htmlBytes, err = htmlreport.RenderFromTemplateFile(*templatePath, vm)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка формування HTML-звіту: %v\n", err)
			return 1
		}
	}

	jsonSaved := false
	if seenSave {
		if err := dataset.SaveNewFile(cleanSave, ds); err != nil {
			fmt.Fprintf(stderr, "Помилка збереження JSON: %v\n", err)
			return 1
		}
		jsonSaved = true
	}

	if seenReport {
		if err := htmlreport.WriteNewReportFile(cleanReport, htmlBytes); err != nil {
			if jsonSaved {
				fmt.Fprintf(stderr, "Помилка запису HTML-звіту: %v (JSON-файл %q уже створено; звіт не завершено).\n", err, cleanSave)
			} else {
				fmt.Fprintf(stderr, "Помилка запису HTML-звіту: %v\n", err)
			}
			return 1
		}
	}

	printReport(stdout, currentMode, ds, input, report, cleanSave, seenSave, cleanReport, seenReport)
	return 0
}

func printReport(
	w io.Writer,
	mode string,
	ds dataset.Dataset,
	input analyzer.AirInput,
	report analyzer.AirReport,
	savePath string,
	hasSave bool,
	reportPath string,
	hasReport bool,
) {
	fmt.Fprintf(w, "=== Аналіз якості повітря (%s) ===\n", variantInfo)
	fmt.Fprintf(w, "Режим запуску: %s | Походження: %s | Одиниці: %s\n", mode, ds.Source, ds.Unit)
	fmt.Fprintf(w, "Об'єкт спостереження: %s\n", report.Subject)
	fmt.Fprintf(w, "Час отримання набору: %s\n", ds.CapturedAt)
	if input.HasSeed() {
		fmt.Fprintf(w, "Кількість вимірювань: %d (seed: %d)\n", report.Count, input.Seed())
	} else {
		fmt.Fprintf(w, "Кількість вимірювань: %d (seed не задано)\n", report.Count)
	}
	fmt.Fprintf(w, "Сума: %.2f | Мінімум: %.2f | Максимум: %.2f | Середнє: %.2f\n",
		report.Sum, report.Min, report.Max, report.Avg)

	fmt.Fprintln(w, "--- Розподіл за категоріями ---")
	for _, cat := range report.Categories {
		fmt.Fprintf(w, "  %s: %d\n", cat.Name, cat.Count)
	}

	fmt.Fprintln(w, "--- Пошук повторів ---")
	fmt.Fprintf(w, "Загальна кількість зайвих повторів: %d\n", report.TotalDuplicateItems())
	if len(report.Duplicates) == 0 {
		fmt.Fprintln(w, "Повторюваних значень немає.")
	} else {
		for _, dup := range report.Duplicates {
			fmt.Fprintf(w, "  Значення %.2f зустрічається %d раз(и)\n", dup.Value, dup.Count)
		}
	}

	fmt.Fprintln(w, "--- Пошук першого вимірювання >= 50 ---")
	if report.HasHighAlert {
		fmt.Fprintf(w, "Перше вимірювання >= 50: індекс %d, значення %.2f\n", report.FirstHighIndex, report.FirstHighResult)
	} else {
		fmt.Fprintln(w, "Перевищень порогу >= 50 не виявлено.")
	}

	if hasSave {
		fmt.Fprintf(w, "JSON збережено: %s\n", savePath)
	}
	if hasReport {
		fmt.Fprintf(w, "HTML-звіт створено: %s\n", reportPath)
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, `%s — консольний аналізатор якості повітря (%s)

Підкоманди:
  analyze   Запуск аналізу в режимі online або offline
  help      Показати цю довідку
  version   Показати версію програми та варіант

Режим online (типовий, також при відсутності --mode):
  --count N          Обов'язковий (5..100)
  --subject TEXT     Обов'язковий (1..100 символів після TrimSpace)
  --seed N           Необов'язковий seed генератора
  --save PATH        Зберегти новий JSON-набір (перезапис існуючого файлу заборонено)
  --report PATH      Створити новий HTML-звіт (перезапис заборонено)
  --template PATH    HTML-шаблон (типово: %s)

Режим offline (потрібне явне --mode offline):
  --input PATH       Вхідний JSON-файл (типово: dataset.json; генератор не викликається)
  --report PATH      Створити новий HTML-звіт (перезапис заборонено)
  --template PATH    HTML-шаблон (типово: %s)

Примітки:
  - Усі вихідні файли створюються лише як нові (заборона перезапису).
  - Шляхи обчислюються від поточного робочого каталогу.
  - Коди завершення: 0 — успіх, 2 — помилка CLI/аргументів, 1 — помилка даних/файлів/шаблону.
`, appName, variantInfo, htmlreport.DefaultTemplatePath, htmlreport.DefaultTemplatePath)
}
func runCopyChecked(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("copy-checked", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var inputPath string
	var outputPath string
	fs.StringVar(&inputPath, "input", "", "шлях до вхідного JSON-файлу")
	fs.StringVar(&outputPath, "output", "", "шлях до вихідного JSON-файлу")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "copy-checked не приймає позиційних аргументів")
		return 2
	}

	inputPath = strings.TrimSpace(inputPath)
	outputPath = strings.TrimSpace(outputPath)
	if inputPath == "" || outputPath == "" {
		fmt.Fprintln(stderr, "потрібно вказати обидва прапорці --input та --output")
		return 2
	}
	if filepath.Clean(inputPath) == filepath.Clean(outputPath) {
		fmt.Fprintln(stderr, "--input і --output не можуть вказувати на один файл")
		return 2
	}

	raw, _, err := dataset.ReadBytesAndValidate(inputPath)
	if err != nil {
		fmt.Fprintf(stderr, "помилка читання або валідації вхідного файлу: %v\n", err)
		return 1
	}

	if err := dataset.SaveRawNewFile(outputPath, raw); err != nil {
		fmt.Fprintf(stderr, "помилка запису вихідного файлу: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "Скопійовано перевірений набір: %s -> %s (%d байт)\n", inputPath, outputPath, len(raw))
	return 0
}
