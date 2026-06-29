package main

import (
	"strings"
	"testing"
)

func TestBuildTableBasic(t *testing.T) {
	rows, err := BuildTable(Options{From: 0, To: 20, Step: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3", len(rows))
	}
	if rows[1].Celsius != 10 || rows[1].Fahrenheit != 50 {
		t.Fatalf("unexpected row: %+v", rows[1])
	}
}

func TestBuildTableNegativeStart(t *testing.T) {
	rows, err := BuildTable(Options{From: -40, To: 0, Step: 20})
	if err != nil {
		t.Fatal(err)
	}
	if rows[0].Fahrenheit != -40 {
		t.Fatalf("got %.1f, want -40.0", rows[0].Fahrenheit)
	}
}

func TestBuildTableRejectsBadStep(t *testing.T) {
	_, err := BuildTable(Options{From: 0, To: 10, Step: 0})
	if err != ErrStep {
		t.Fatalf("got %v, want %v", err, ErrStep)
	}
}

func TestBuildTableRejectsReverseRange(t *testing.T) {
	_, err := BuildTable(Options{From: 10, To: 0, Step: 1})
	if err != ErrRange {
		t.Fatalf("got %v, want %v", err, ErrRange)
	}
}

func TestReadSpecs(t *testing.T) {
	input := "# archive ranges\n0 20 10\n\n100 120 5\n"
	specs, err := ReadSpecs(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 2 {
		t.Fatalf("got %d specs, want 2", len(specs))
	}
	if specs[1].From != 100 || specs[1].To != 120 || specs[1].Step != 5 {
		t.Fatalf("unexpected spec: %+v", specs[1])
	}
}

func TestReadSpecsRejectsShortLine(t *testing.T) {
	_, err := ReadSpecs(strings.NewReader("0 10\n"))
	if err == nil {
		t.Fatal("expected an error")
	}
}
