package handlers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompareReadsJudgeFilesOutsideTheBox(t *testing.T) {
	const good = "time:0.010\n"

	tests := []struct {
		name  string
		meta  string
		setup func(t *testing.T, box, judge string)
		want  string
	}{
		{"same output", good, func(t *testing.T, box, judge string) {
			write(t, box, "out.txt", "42\n")
		}, "ac"},
		{"different output", good, func(t *testing.T, box, judge string) {
			write(t, box, "out.txt", "41\n")
		}, "wa"},
		{"answer file planted in the box", good, func(t *testing.T, box, judge string) {
			write(t, box, "out.txt", "41\n")
			write(t, box, "expOut.txt", "41\n")
		}, "wa"},
		{"meta file planted in the box", "status:RE\nexitcode:1\n", func(t *testing.T, box, judge string) {
			write(t, box, "out.txt", "42\n")
			write(t, box, "meta.txt", good)
		}, "re"},
		{"output linked to the answer", good, func(t *testing.T, box, judge string) {
			if err := os.Symlink(filepath.Join(judge, "expOut.txt"), filepath.Join(box, "out.txt")); err != nil {
				t.Fatal(err)
			}
		}, "ie"},
		{"output missing", good, func(t *testing.T, box, judge string) {}, "ie"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			box, judge := t.TempDir(), t.TempDir()
			write(t, judge, "expOut.txt", "42\n")
			write(t, judge, "meta.txt", tt.meta)
			tt.setup(t, box, judge)

			var maxTime, maxRSS float32
			precision := "0.01"
			handler := &Handler{}

			got := "ac"
			handler.Compare(box, judge, &maxTime, &maxRSS, &got, false)
			if got != tt.want {
				t.Errorf("Compare: got %q, want %q", got, tt.want)
			}

			got = "ac"
			handler.CompareFloat(box, judge, &maxTime, &maxRSS, &got, false, &precision)
			if got != tt.want {
				t.Errorf("CompareFloat: got %q, want %q", got, tt.want)
			}
		})
	}
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
