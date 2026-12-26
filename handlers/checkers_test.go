package handlers

import (
	"os/exec"
	"testing"
)

func TestTestlibCheckers(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("make", "-j", "4", "-C", "../checker_source", "TARGET_DIR="+dir).CombinedOutput(); err != nil {
		t.Fatalf("building the checkers: %v: %s", err, out)
	}
	t.Setenv("CHECKER_DIR", dir)
	if missing := MissingCheckers(); len(missing) > 0 {
		t.Fatalf("missing checkers: %v", missing)
	}

	tests := []struct {
		checker, output, expected, want string
	}{
		{"default_checker", "1 2\n3\n", "1 2\n3", "ac"},
		{"default_checker", "1\r\n2\r\n", "1\n2\n", "ac"},
		{"default_checker", "1 2\n4\n", "1 2\n3\n", "wa"},
		{"default_checker", "", "1\n", "wa"},
		{"strict_checker", "1 2\n", "1 2\n", "ac"},
		{"strict_checker", "1  2\n", "1 2\n", "pe"},
		{"strict_checker", "1 3\n", "1 2\n", "wa"},
		{"int_checker", "5 -7\n", "5 -7\n", "ac"},
		{"int_checker", "5 8\n", "5 -7\n", "wa"},
		{"int_checker", "abc\n", "5\n", "pe"},
		{"int_checker", "YES 5\n", "YES 5\n", "ac"},
		{"int_checker", "NO\n", "YES 5\n", "wa"},
		{"int_checker", "99999999999999999999\n", "99999999999999999999\n", "ac"},
		{"float_checker", "1.0000001\n", "1\n", "ac"},
		{"float_checker", "1.1\n", "1\n", "wa"},
		{"float_checker", "Case 1: 2.5000001\n", "Case 1: 2.5\n", "ac"},
		{"float_checker", "Case 1: 2.6\n", "Case 1: 2.5\n", "wa"},
		{"float_checker", "nan\n", "1\n", "pe"},
		{"float_checker", "1 2\n", "1\n", "wa"},
		{"unordered_checker", "3 1 2\n", "1 2 3\n", "ac"},
		{"unordered_checker", "3 1 1\n", "1 2 3\n", "wa"},
	}

	for _, tt := range tests {
		t.Run(tt.checker+"/"+tt.want, func(t *testing.T) {
			box, judge := t.TempDir(), t.TempDir()
			write(t, box, "in.txt", "")
			write(t, box, "out.txt", tt.output)
			write(t, judge, "expOut.txt", tt.expected)
			write(t, judge, "meta.txt", "time:0.010\n")

			var maxTime, maxRSS float32
			got := ""
			if tt.checker == "float_checker" {
				precision := "1e-6"
				(&Handler{}).CompareFloatWithTestlib(box, judge, &maxTime, &maxRSS, &got, &precision)
			} else {
				(&Handler{}).CompareWithTestlib(box, judge, &maxTime, &maxRSS, &got, tt.checker)
			}
			if got != tt.want {
				t.Errorf("output %q, expected %q: got %q, want %q", tt.output, tt.expected, got, tt.want)
			}
		})
	}
}
