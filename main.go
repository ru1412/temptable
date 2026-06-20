package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("temptable", flag.ContinueOnError)
	fs.SetOutput(stderr)
	from := fs.Int("from", 0, "first Celsius value")
	to := fs.Int("to", 100, "last Celsius value")
	step := fs.Int("step", 10, "Celsius increment")
	input := fs.String("input", "", "file with extra ranges, or - for stdin")
	noHeader := fs.Bool("no-header", false, "omit the header row")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	base := Options{From: *from, To: *to, Step: *step}
	rows, err := BuildTable(base)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	printTable(stdout, rows, !*noHeader)

	if *input == "" {
		return 0
	}

	var source io.Reader
	if *input == "-" {
		source = stdin
	} else {
		file, err := os.Open(*input)
		if err != nil {
			fmt.Fprintf(stderr, "open input: %v\n", err)
			return 1
		}
		defer file.Close()
		source = file
	}

	specs, err := ReadSpecs(source)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	for _, spec := range specs {
		extra, err := BuildTable(spec)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout)
		printTable(stdout, extra, !*noHeader)
	}
	return 0
}

func printTable(w io.Writer, rows []Row, header bool) {
	if header {
		fmt.Fprintln(w, "Celsius\tFahrenheit")
	}
	for _, row := range rows {
		fmt.Fprintf(w, "%d\t%.1f\n", row.Celsius, row.Fahrenheit)
	}
}

func ReadSpecs(r io.Reader) ([]Options, error) {
	scanner := bufio.NewScanner(r)
	var specs []Options
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 3 {
			return nil, fmt.Errorf("line %d: expected from to step", lineNo)
		}
		values := [3]int{}
		for i, field := range fields {
			n, err := strconv.Atoi(field)
			if err != nil {
				return nil, fmt.Errorf("line %d: %q is not an integer", lineNo, field)
			}
			values[i] = n
		}
		specs = append(specs, Options{From: values[0], To: values[1], Step: values[2]})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan input: %w", err)
	}
	return specs, nil
}
