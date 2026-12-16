package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Andrey20201/04-air-quality/analyzer"
	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/airquality"
)

const (
	appName     = "04-air-quality"
	appVersion  = "1.0.0"
	variantInfo = "Варіант 3: Аналізатор якості повітря (мкг/м³)"
)

func main() {
	code := run(os.Args[1:], os.Stdout, os.Stderr)
	os.Exit(code)
}

func run(args []string, stdout, stderr io.Writer) int {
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
		return runAnalyze(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\nВикористайте '%s help' для довідки.\n", args[0], appName)
		return 2
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "%s — %s\n\n", appName, variantInfo)
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintf(w, "  %s analyze --count <5..100> --subject <місто> [--seed <число>]\n", appName)
	fmt.Fprintf(w, "  %s help\n", appName)
	fmt.Fprintf(w, "  %s version\n\n", appName)
	fmt.Fprintln(w, "Підкоманди:")
	fmt.Fprintln(w, "  analyze   Згенерувати та проаналізувати показники якості повітря")
	fmt.Fprintln(w, "  help      Показати цю довідку")
	fmt.Fprintln(w, "  version   Показати версію програми")
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var count int
	var subject string
	var seed int64

	fs.IntVar(&count, "count", 0, "Кількість показників для генерації (від 5 до 100, обов'язково)")
	fs.StringVar(&subject, "subject", "", "Назва міста або об'єкта спостереження (обов'язково)")
	fs.Int64Var(&seed, "seed", 0, "Початкове значення генератора (необов'язково)")

	fs.Usage = func() {
		fmt.Fprintf(stderr, "%s — %s\n\n", appName, variantInfo)
		fmt.Fprintf(stderr, "Використання: %s analyze --count <5..100> --subject <місто> [--seed <число>]\n\n", appName)
		fmt.Fprintln(stderr, "Прапорці:")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка: зайві позиційні аргументи: %v\n", fs.Args())
		return 2
	}

	setFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})

	if !setFlags["count"] {
		fmt.Fprintln(stderr, "Помилка: не вказано обов'язковий прапорець --count")
		return 2
	}
	if !setFlags["subject"] {
		fmt.Fprintln(stderr, "Помилка: не вказано обов'язковий прапорець --subject")
		return 2
	}

	input, err := analyzer.NewAirInput(subject, count, seed, setFlags["seed"])
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аргументів: %v\n", err)
		return 2
	}

	var values []float64
	if input.HasSeed() {
		values, err = airquality.GenerateWithSeed(input.Count(), input.Subject(), input.Seed())
	} else {
		values, err = airquality.Generate(input.Count(), input.Subject())
	}
	if err != nil {
		fmt.Fprintf(stderr, "Помилка генератора даних: %v\n", err)
		return 1
	}

	report, err := analyzer.Analyze(input, values)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу даних: %v\n", err)
		return 1
	}

	printReport(stdout, values, report)
	return 0
}

func printReport(w io.Writer, values []float64, report analyzer.AirReport) {
	fmt.Fprintf(w, "Об'єкт спостереження: %s\n", report.Subject)
	fmt.Fprintf(w, "Отримані дані (мкг/м³): %v\n", values)

	fmt.Fprintln(w, "\n--- Статистика ---")
	fmt.Fprintf(w, "Кількість показників: %d\n", report.Count)
	fmt.Fprintf(w, "Мінімальна концентрація: %.2f\n", report.Min)
	fmt.Fprintf(w, "Максимальна концентрація: %.2f\n", report.Max)
	fmt.Fprintf(w, "Сума всіх показників: %.2f\n", report.Sum)
	fmt.Fprintf(w, "Середня концентрація: %.2f\n", report.Avg)

	fmt.Fprintln(w, "\n--- Частота категорій ---")
	for _, cat := range report.Categories {
		fmt.Fprintf(w, "%s: %d\n", cat.Name, cat.Count)
	}

	fmt.Fprintln(w, "\n--- Пошук повторів ---")
	fmt.Fprintf(w, "Загальна кількість зайвих повторів: %d\n", report.TotalDuplicateItems())
	if len(report.Duplicates) == 0 {
		fmt.Fprintln(w, "Повторюваних значень не знайдено.")
	} else {
		for _, dup := range report.Duplicates {
			fmt.Fprintf(w, "Значення %.2f зустрічається %d раз(и)\n", dup.Value, dup.Count)
		}
	}

	fmt.Fprintln(w, "\n--- Пошук першого вимірювання >= 50 ---")
	if report.HasHighAlert {
		fmt.Fprintf(w, "Перше вимірювання >= 50: індекс %d, значення %.2f\n", report.FirstHighIndex, report.FirstHighResult)
	} else {
		fmt.Fprintln(w, "Усі вимірювання менше 50.")
	}
}
