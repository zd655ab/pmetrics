package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type config struct {
	root string
	top  int
}

func parseArgs(args []string) (config, error) {
	cfg := config{top: 10}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--top":
			i++
			if i >= len(args) {
				return config{}, fmt.Errorf("--top needs a value")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 {
				return config{}, fmt.Errorf("--top must be a positive integer")
			}
			cfg.top = n
		case strings.HasPrefix(arg, "-"):
			return config{}, fmt.Errorf("unknown flag %s", arg)
		case cfg.root == "":
			cfg.root = arg
		default:
			return config{}, fmt.Errorf("unexpected argument %s", arg)
		}
	}
	if cfg.root == "" {
		return config{}, fmt.Errorf("usage: pmetrics prompts/ --top 10")
	}
	return cfg, nil
}

func promptFiles(root string) ([]string, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return []string{root}, nil
	}
	var paths []string
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".txt" || ext == ".md" || ext == ".prompt" {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	return paths, nil
}

func formatReport(report Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "files=%d words=%d mean_words=%.1f unique_ratio=%.2f repeated_bigrams=%d\n",
		report.Files, report.TotalWords, report.MeanWords, report.UniqueRatio, report.RepeatedBigrams)
	if len(report.TopWords) > 0 {
		b.WriteString("top words:\n")
		for _, item := range report.TopWords {
			fmt.Fprintf(&b, "  %4d %s\n", item.Count, item.Word)
		}
	}
	if len(report.TopBigrams) > 0 {
		b.WriteString("top bigrams:\n")
		for _, item := range report.TopBigrams {
			fmt.Fprintf(&b, "  %4d %s\n", item.Count, item.Phrase)
		}
	}
	return b.String()
}

func run(args []string) error {
	cfg, err := parseArgs(args)
	if err != nil {
		return err
	}
	paths, err := promptFiles(cfg.root)
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return fmt.Errorf("no prompt files found in %s", cfg.root)
	}
	report, err := BuildReport(paths, cfg.top)
	if err != nil {
		return err
	}
	fmt.Print(formatReport(report))
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "pmetrics:", err)
		os.Exit(1)
	}
}
