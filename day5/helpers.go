package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type IDRange struct {
	start int
	end   int
}

func readInput(filename string) ([]IDRange, []int, error) {
	f, err := os.Open(filename)
	if err != nil {
		return []IDRange{}, []int{}, err
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	rangesChunk := []string{}
	idsChunk := []string{}
	currentChunk := []string{}

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			rangesChunk = append(rangesChunk, currentChunk...)
			currentChunk = []string{}
		} else {
			currentChunk = append(currentChunk, scanner.Text())
		}
	}
	idsChunk = append(idsChunk, currentChunk...)

	if err := scanner.Err(); err != nil {
		return []IDRange{}, []int{}, err
	}

	ranges, err := buildRanges(rangesChunk)
	if err != nil {
		return []IDRange{}, []int{}, err
	}

	ids, err := buildIDs(idsChunk)
	if err != nil {
		return []IDRange{}, []int{}, err
	}

	return ranges, ids, nil
}

func buildRanges(r []string) ([]IDRange, error) {
	ranges := make([]IDRange, len(r))
	for i, possibleRange := range r {
		freshRange, err := newRange(possibleRange)
		if err != nil {
			return []IDRange{}, err
		}

		ranges[i] = freshRange
	}

	return ranges, nil
}

func buildIDs(r []string) ([]int, error) {
	ids := make([]int, len(r))

	for i, id := range r {
		intId, err := strconv.Atoi(id)
		if err != nil {
			return []int{}, err
		}
		ids[i] = intId
	}

	return ids, nil
}

func newRange(text string) (IDRange, error) {
	parts := strings.Split(text, "-")
	if len(parts) != 2 {
		return IDRange{}, fmt.Errorf("error: invalid range length")
	}

	if parts[0] > parts[1] {
		return IDRange{}, fmt.Errorf("error: invalid range")
	}

	start, err := strconv.Atoi(parts[0])
	if err != nil {
		return IDRange{}, err
	}

	end, err := strconv.Atoi(parts[1])
	if err != nil {
		return IDRange{}, err
	}

	return IDRange{start: start, end: end}, nil
}

func (r IDRange) isInIDRange(id int) bool {
	return id >= r.start && id <= r.end
}

func (r IDRange) overlaps(other IDRange) bool {
	return !(r.end < other.start || other.end < r.start)
}

func combineRanges(r1 IDRange, r2 IDRange) IDRange {
	start := min(r1.start, r2.start)
	end := max(r1.end, r2.end)
	return IDRange{start, end}
}

func cmpRanges(r1 IDRange, r2 IDRange) int {
	return r1.start - r2.start
}
