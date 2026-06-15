package main

import (
	"errors"
	"fmt"
)

const maxRows = 10000

var ErrRange = errors.New("from must be less than or equal to to")
var ErrStep = errors.New("step must be greater than zero")
var ErrRows = errors.New("range produces too many rows")

type Options struct {
	From, To, Step int
}

type Row struct {
	Celsius    int
	Fahrenheit float64
}

func BuildTable(opts Options) ([]Row, error) {
	if opts.From > opts.To {
		return nil, ErrRange
	}
	if opts.Step <= 0 {
		return nil, ErrStep
	}
	count := (opts.To-opts.From)/opts.Step + 1
	if count > maxRows {
		return nil, fmt.Errorf("%w: %d rows", ErrRows, count)
	}
	rows := make([]Row, 0, count)
	for i := 0; i < count; i++ {
		c := opts.From + i*opts.Step
		rows = append(rows, Row{
			Celsius:    c,
			Fahrenheit: float64(c)*9/5 + 32,
		})
	}
	return rows, nil
}
