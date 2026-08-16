# pmetrics

Scans a directory of prompt files and prints length plus repetition stats. Files are read line by line with `bufio.Scanner`; extensions are `.txt`, `.md`, and `.prompt`.

```sh
go run . prompts/ --top 10
```

Output starts with `files=`, `words=`, `mean_words=`, `unique_ratio=`, and `repeated_bigrams=`, then the top words and bigrams. `--top` must be a positive integer.

Run tests:

```sh
go test ./...
```

Clone:

```sh
git clone https://github.com/zd655ab/pmetrics
```
