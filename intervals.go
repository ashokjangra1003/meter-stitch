package main

import (
	"fmt"
)

type Input struct {
	Modulus  int   `json:"modulus"`
	Readings []int `json:"readings"`
}

// Intervals recovers interval usage across rollovers of a cumulative power meter.
func Intervals(in Input) ([]int, error) {
	var zero []int
	if in.Modulus < 2 {
		return zero, fmt.Errorf("invalid modulus")
	}
	out := []int{}
	for i, n := range in.Readings {
		if n < 0 || n >= in.Modulus {
			return zero, fmt.Errorf("reading outside meter range")
		}
		if i == 0 {
			continue
		}
		diff := n - in.Readings[i-1]
		if diff < 0 {
			diff += in.Modulus
		}
		out = append(out, diff)
	}
	return out, nil
}
