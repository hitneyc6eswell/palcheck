package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizeCandidate(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"punctuation", "A man, a plan!", "amanaplan"},
		{"digits", "12-21", "1221"},
		{"unicode", "Élé—éle", "élééle"},
		{"symbols only", "---", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeCandidate(tc.input); got != tc.want {
				t.Fatalf("NormalizeCandidate(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestCheck(t *testing.T) {
	cases := []struct {
		input      string
		palindrome bool
	}{
		{"a-man-a-plan", false},
		{"Never odd or even", true},
		{"ssh config", false},
		{"12-21", true},
		{"", false},
	}
	for _, tc := range cases {
		result, err := Check(tc.input)
		if tc.input == "" {
			if err == nil {
				t.Fatalf("Check(%q) expected error", tc.input)
			}
			continue
		}
		if err != nil {
			t.Fatalf("Check(%q) returned error: %v", tc.input, err)
		}
		if result.Palindrome != tc.palindrome {
			t.Fatalf("Check(%q).Palindrome = %v, want %v", tc.input, result.Palindrome, tc.palindrome)
		}
	}
}

func TestRunTextOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"a-man-a-plan", "Never odd or even"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit code = %d, want 0; stderr=%q", code, stderr.String())
	}
	output := stdout.String()
	if !strings.Contains(output, "a-man-a-plan: not palindrome") {
		t.Fatalf("stdout missing non-palindrome line: %q", output)
	}
	if !strings.Contains(output, "Never odd or even: palindrome") {
		t.Fatalf("stdout missing palindrome line: %q", output)
	}
}

func TestRunJSONOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--json", "Never odd or even"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit code = %d, want 0; stderr=%q", code, stderr.String())
	}
	var got report
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("decode JSON: %v; output=%q", err, stdout.String())
	}
	if len(got.Results) != 1 || !got.Results[0].Palindrome {
		t.Fatalf("unexpected JSON report: %+v", got)
	}
	if got.Results[0].Normalized != "neveroddoreven" {
		t.Fatalf("normalized = %q, want neveroddoreven", got.Results[0].Normalized)
	}
}

func TestRunInvalidCandidate(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"..."}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "no letters or digits") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunNoArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("run exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "provide at least one candidate") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
