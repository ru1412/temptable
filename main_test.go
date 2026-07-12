package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunPrintsTable(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--from", "0", "--to", "20", "--step", "10"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errOut.String())
	}
	text := out.String()
	if !strings.Contains(text, "Celsius\tFahrenheit") {
		t.Fatalf("missing header: %q", text)
	}
	if !strings.Contains(text, "10\t50.0") {
		t.Fatalf("missing row: %q", text)
	}
}

func TestRunInvalidRange(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--from", "10", "--to", "0"}, strings.NewReader(""), &out, &errOut)
	if code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "from must be") {
		t.Fatalf("unexpected stderr: %q", errOut.String())
	}
}

func TestRunInputFromStdin(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--from", "0", "--to", "0", "--step", "1", "--input", "-"}, strings.NewReader("10 20 10\n"), &out, &errOut)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errOut.String())
	}
	text := out.String()
	if !strings.Contains(text, "10\t50.0") || !strings.Contains(text, "20\t68.0") {
		t.Fatalf("missing extra rows: %q", text)
	}
}

func TestRunNoHeader(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--from", "0", "--to", "0", "--step", "1", "--no-header"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if strings.Contains(out.String(), "Celsius") {
		t.Fatalf("header should be omitted: %q", out.String())
	}
}
