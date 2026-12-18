package main

import (
	"testing"
)

func TestPromptFilesEmptyDir(t *testing.T) {
	paths, err := promptFiles(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 0 {
		t.Fatalf("paths = %v", paths)
	}
}
