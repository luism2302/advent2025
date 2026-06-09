package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type IDRange struct {
	lowerLimit int
	upperLimit int
}

func (r IDRange) String() string {
	return fmt.Sprintf("Range{lower: %d, upper: %d}", r.lowerLimit, r.upperLimit)
}

func buildIDRanges(filename string) ([]IDRange, error) {
	fmt.Printf("Reading from: %s\n", filename)
	file, err := os.ReadFile(filename)
	if err != nil {
		return []IDRange{}, fmt.Errorf("error: couldn't read file: %w", err)
	}

	parts := strings.Split(string(file), ",")

	ranges := make([]IDRange, len(parts))

	for i, interval := range parts {
		builtRange, err := newRange(interval)
		if err != nil {
			return []IDRange{}, err
		}
		ranges[i] = builtRange
	}

	return ranges, nil
}

func defineInput(flag string) (string, error) {
	switch flag {
	case "prod":
		return "input.txt", nil
	case "example":
		return "example.txt", nil
	default:
		return "", fmt.Errorf("error: unkown flag: %s", flag)
	}
}

func newRange(rangeStr string) (IDRange, error) {
	bounds := strings.Split(rangeStr, "-")
	if len(bounds) < 2 {
		return IDRange{}, fmt.Errorf("error: bad range input %s", rangeStr)
	}
	lower, err := strconv.Atoi(bounds[0])
	if err != nil {
		return IDRange{}, fmt.Errorf("error: unable to convert to number %s", bounds[0])
	}

	upper, err := strconv.Atoi(bounds[1])
	if err != nil {
		return IDRange{}, fmt.Errorf("error: unable to convert to number %s", bounds[1])
	}

	return IDRange{lowerLimit: lower, upperLimit: upper}, nil
}

func (r IDRange) InvalidIDsPart1() []int {
	invalidIDs := []int{}

	for i := r.lowerLimit; i <= r.upperLimit; i++ {
		id := strconv.Itoa(i)
		if len(id)%2 != 0 {
			continue
		}

		firstHalf := id[:len(id)/2]
		secondHalf := id[len(id)/2:]

		if firstHalf == secondHalf {
			invalidIDs = append(invalidIDs, i)
		}
	}

	return invalidIDs
}

func (r IDRange) InvalidIDsPart2() []int {
	invalidIDs := []int{}
	for i := r.lowerLimit; i <= r.upperLimit; i++ {
		id := strconv.Itoa(i)
		if isInvalid(id) {
			fmt.Printf("Found invalid ID: %s\n", id)
			invalidIDs = append(invalidIDs, i)
		}
	}

	return invalidIDs
}

func isInvalid(id string) bool {
	if len(id) < 2 {
		return false
	}
	mid := len(id) / 2
	for i := 1; i <= mid; i++ {
		sequence := id[:i]
		repeat := len(id) / len(sequence)
		recreatedID := strings.Repeat(sequence, repeat)
		if id == recreatedID {
			return true
		}
	}

	return false
}
