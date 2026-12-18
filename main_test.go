package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOnlineToOfflineCycleAndNoGeneratorInOffline(t *testing.T) {
	dir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	// Копіюємо довірений шаблон у тимчасовий робочий каталог.
	tmplBytes, err := os.ReadFile(filepath.Join(origWD, "report.tmpl.html"))
	if err != nil {
		t.Fatalf("читання report.tmpl.html: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.tmpl.html"), tmplBytes, 0o600); err != nil {
		t.Fatalf("запис report.tmpl.html у temp dir: %v", err)
	}

	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}

	fixedNow := time.Date(2026, 12, 18, 2, 15, 0, 0, time.FixedZone("EET", 2*3600))
	genCalls := 0
	mockGen := func(count int, subject string) ([]float64, error) {
		genCalls++
		return []float64{10.0, 20.0, 20.0, 55.0, 12.0}, nil
	}
	mockSeedGen := func(count int, subject string, seed int64) ([]float64, error) {
		genCalls++
		return []float64{10.0, 20.0, 20.0, 55.0, 12.0}, nil
	}

	var outOnline, errOnline bytes.Buffer
	code := runWithDeps(
		[]string{"analyze", "--mode", "online", "--count", "5", "--subject", "Вінниця", "--save", "dataset.json", "--report", "online.html"},
		&outOnline,
		&errOnline,
		func() time.Time { return fixedNow },
		mockGen,
		mockSeedGen,
	)
	if code != 0 {
		t.Fatalf("online очікував код 0, отримано %d (stderr: %s)", code, errOnline.String())
	}
	if genCalls != 1 {
		t.Fatalf("очікувався 1 виклик генератора у online, отримано %d", genCalls)
	}

	// Офлайн-режим за типовим шляхом dataset.json не повинен викликати генератор.
	var outOffline, errOffline bytes.Buffer
	code = runWithDeps(
		[]string{"analyze", "--mode", "offline", "--report", "offline.html"},
		&outOffline,
		&errOffline,
		func() time.Time { return fixedNow.Add(10 * time.Minute) },
		func(count int, subject string) ([]float64, error) {
			t.Fatal("генератор не повинен викликатися у режимі offline")
			return nil, nil
		},
		func(count int, subject string, seed int64) ([]float64, error) {
			t.Fatal("генератор із seed не повинен викликатися у режимі offline")
			return nil, nil
		},
	)
	if code != 0 {
		t.Fatalf("offline очікував код 0, отримано %d (stderr: %s)", code, errOffline.String())
	}
	if !strings.Contains(outOffline.String(), "Сума: 117.00") {
		t.Fatalf("очікувались однакові результати аналізу в offline, отримано:\n%s", outOffline.String())
	}
}

func TestCLIIncompatibleFlagsAndPartialWriteFailure(t *testing.T) {
	dir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	tmplBytes, err := os.ReadFile(filepath.Join(origWD, "report.tmpl.html"))
	if err != nil {
		t.Fatalf("читання шаблону: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "report.tmpl.html"), tmplBytes, 0o600); err != nil {
		t.Fatalf("запис шаблону: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}

	nowFn := func() time.Time {
		return time.Date(2026, 12, 18, 2, 20, 0, 0, time.UTC)
	}
	genFn := func(count int, subject string) ([]float64, error) {
		return []float64{8.0, 9.0, 10.0, 11.0, 12.0}, nil
	}

	// Заборонений --count у режимі offline -> код 2, файл не створюється.
	var out, errBuf bytes.Buffer
	code := runWithDeps(
		[]string{"analyze", "--mode", "offline", "--count", "5", "--save", "should_not_exist.json"},
		&out,
		&errBuf,
		nowFn,
		genFn,
		nil,
	)
	if code != 2 {
		t.Fatalf("очікувався код 2, отримано %d", code)
	}
	if _, err := os.Stat("should_not_exist.json"); !os.IsNotExist(err) {
		t.Fatal("вихідний файл не повинен створюватися при помилці CLI (код 2)")
	}

	// Однакові шляхи --save та --report -> код 2.
	out.Reset()
	errBuf.Reset()
	code = runWithDeps(
		[]string{"analyze", "--count", "5", "--subject", "Вінниця", "--save", "same.out", "--report", "same.out"},
		&out,
		&errBuf,
		nowFn,
		genFn,
		nil,
	)
	if code != 2 {
		t.Fatalf("очікувався код 2 для однакових --save і --report, отримано %d", code)
	}

	// JSON збережено, але шлях HTML недоступний (відсутній батьківський каталог) -> код 1 і згадка створеного JSON.
	out.Reset()
	errBuf.Reset()
	code = runWithDeps(
		[]string{"analyze", "--count", "5", "--subject", "Вінниця", "--save", "saved.json", "--report", filepath.Join("no_such_dir", "out.html")},
		&out,
		&errBuf,
		nowFn,
		genFn,
		nil,
	)
	if code != 1 {
		t.Fatalf("очікувався код 1 при помилці запису HTML, отримано %d", code)
	}
	if _, err := os.Stat("saved.json"); err != nil {
		t.Fatalf("очікувалось, що saved.json буде створено перед спробою запису HTML: %v", err)
	}
	if !strings.Contains(errBuf.String(), "saved.json") {
		t.Fatalf("очікувалось явне повідомлення про вже створений JSON у stderr, отримано: %s", errBuf.String())
	}
}
