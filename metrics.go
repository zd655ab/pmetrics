package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
)

var tokenPattern = regexp.MustCompile(`[A-Za-z0-9']+`)

type FileMetrics struct {
	Path            string
	Bytes           int
	Lines           int
	Words           int
	UniqueWords     int
	UniqueRatio     float64
	RepeatedBigrams int
	MaxBigramCount  int
}

type WordCount struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

type BigramCount struct {
	Phrase string `json:"phrase"`
	Count  int    `json:"count"`
}

type Report struct {
	Files           int           `json:"files"`
	TotalWords      int           `json:"total_words"`
	MeanWords       float64       `json:"mean_words"`
	UniqueRatio     float64       `json:"unique_ratio"`
	RepeatedBigrams int           `json:"repeated_bigrams"`
	TopWords        []WordCount   `json:"top_words"`
	TopBigrams      []BigramCount `json:"top_bigrams"`
}

type scanResult struct {
	metrics FileMetrics
	words   map[string]int
	bigrams map[string]int
}

func tokenize(line string) []string {
	raw := tokenPattern.FindAllString(strings.ToLower(line), -1)
	out := raw[:0]
	for _, token := range raw {
		token = strings.Trim(token, "'")
		if token != "" {
			out = append(out, token)
		}
	}
	return out
}

func scanPrompt(r io.Reader, path string) (scanResult, error) {
	res := scanResult{metrics: FileMetrics{Path: path}, words: make(map[string]int), bigrams: make(map[string]int)}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	prev := ""
	for scanner.Scan() {
		line := scanner.Text()
		res.metrics.Lines++
		res.metrics.Bytes += len(line) + 1
		for _, token := range tokenize(line) {
			res.metrics.Words++
			res.words[token]++
			if prev != "" {
				res.bigrams[prev+" "+token]++
			}
			prev = token
		}
	}
	if err := scanner.Err(); err != nil {
		return scanResult{}, fmt.Errorf("%s: %w", path, err)
	}
	res.metrics.UniqueWords = len(res.words)
	if res.metrics.Words > 0 {
		res.metrics.UniqueRatio = float64(res.metrics.UniqueWords) / float64(res.metrics.Words)
	}
	for _, count := range res.bigrams {
		if count > 1 {
			res.metrics.RepeatedBigrams++
		}
		if count > res.metrics.MaxBigramCount {
			res.metrics.MaxBigramCount = count
		}
	}
	return res, nil
}

func AnalyzeReader(r io.Reader, path string) (FileMetrics, error) {
	res, err := scanPrompt(r, path)
	if err != nil {
		return FileMetrics{}, err
	}
	return res.metrics, nil
}

func BuildReport(paths []string, topN int) (Report, error) {
	if topN < 1 {
		topN = 1
	}
	report := Report{}
	words := make(map[string]int)
	bigrams := make(map[string]int)
	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			return Report{}, fmt.Errorf("%s: %w", path, err)
		}
		res, scanErr := scanPrompt(file, path)
		closeErr := file.Close()
		if scanErr != nil {
			return Report{}, scanErr
		}
		if closeErr != nil {
			return Report{}, fmt.Errorf("%s: %w", path, closeErr)
		}
		report.Files++
		report.TotalWords += res.metrics.Words
		report.RepeatedBigrams += res.metrics.RepeatedBigrams
		for word, count := range res.words {
			words[word] += count
		}
		for phrase, count := range res.bigrams {
			bigrams[phrase] += count
		}
	}
	if report.Files > 0 {
		report.MeanWords = float64(report.TotalWords) / float64(report.Files)
	}
	if report.TotalWords > 0 {
		report.UniqueRatio = float64(len(words)) / float64(report.TotalWords)
	}
	report.TopWords = topWords(words, topN)
	report.TopBigrams = topBigrams(bigrams, topN)
	return report, nil
}

func topWords(counts map[string]int, limit int) []WordCount {
	out := make([]WordCount, 0, len(counts))
	for word, count := range counts {
		out = append(out, WordCount{Word: word, Count: count})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count == out[j].Count {
			return out[i].Word < out[j].Word
		}
		return out[i].Count > out[j].Count
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func topBigrams(counts map[string]int, limit int) []BigramCount {
	out := make([]BigramCount, 0, len(counts))
	for phrase, count := range counts {
		out = append(out, BigramCount{Phrase: phrase, Count: count})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count == out[j].Count {
			return out[i].Phrase < out[j].Phrase
		}
		return out[i].Count > out[j].Count
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}
