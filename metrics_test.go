package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTokenize(t *testing.T) {
	got := tokenize("Hello, hello! Don't stop.")
	want := []string{"hello", "hello", "don't", "stop"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
}

func TestAnalyzeReader(t *testing.T) {
	input := "alpha beta beta\nbeta gamma\n"
	metrics, err := AnalyzeReader(strings.NewReader(input), "prompt.txt")
	if err != nil {
		t.Fatal(err)
	}
	if metrics.Lines != 2 || metrics.Words != 5 || metrics.UniqueWords != 3 {
		t.Fatalf("unexpected metrics: %+v", metrics)
	}
	if metrics.RepeatedBigrams != 1 {
		t.Fatalf("repeated bigrams = %d", metrics.RepeatedBigrams)
	}
	if metrics.UniqueRatio < 0.59 || metrics.UniqueRatio > 0.61 {
		t.Fatalf("unique ratio = %f", metrics.UniqueRatio)
	}
}

func TestParseArgs(t *testing.T) {
	cfg, err := parseArgs([]string{"prompts/", "--top", "5"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.root != "prompts/" || cfg.top != 5 {
		t.Fatalf("cfg = %+v", cfg)
	}
	if _, err := parseArgs([]string{"--top", "0", "prompts/"}); err == nil {
		t.Fatal("expected error for zero top")
	}
}

func TestBuildReport(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "a.txt")
	second := filepath.Join(dir, "b.prompt")
	if err := os.WriteFile(first, []byte("red blue blue\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("blue green\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := BuildReport([]string{first, second}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if report.Files != 2 || report.TotalWords != 5 {
		t.Fatalf("report = %+v", report)
	}
	if len(report.TopWords) != 2 || report.TopWords[0].Word != "blue" || report.TopWords[0].Count != 3 {
		t.Fatalf("top words = %+v", report.TopWords)
	}
	if len(report.TopBigrams) == 0 {
		t.Fatal("expected bigrams")
	}
}

func TestPromptFilesFiltersExtensions(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{"a.txt": "x", "b.md": "y", "c.prompt": "z", "d.json": "{}"}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	paths, err := promptFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 3 {
		t.Fatalf("paths = %v", paths)
	}
}
