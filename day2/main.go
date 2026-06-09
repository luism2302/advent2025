package main

import (
	"flag"
	"fmt"
	"log"
	"slices"
)

func main() {
	inputFlag := flag.String("input", "example", "specifies whether to use example or real input")
	flag.Parse()

	filename, err := defineInput(*inputFlag)
	if err != nil {
		log.Fatal(err)
	}

	ranges, err := buildIDRanges(filename)
	if err != nil {
		log.Fatal(err)
	}

	invalidIdsPart1 := []int{}
	for _, r := range ranges {
		invalidIdsPart1 = slices.Concat(invalidIdsPart1, r.InvalidIDsPart1())
	}

	invalidIdsPart2 := []int{}
	for _, r := range ranges {
		invalidIdsPart2 = slices.Concat(invalidIdsPart2, r.InvalidIDsPart2())
	}

	part1Ans := 0
	for _, invalidId := range invalidIdsPart1 {
		part1Ans += invalidId
	}

	part2Ans := 0
	for _, invalidId := range invalidIdsPart2 {
		part2Ans += invalidId
	}
	fmt.Printf("Answer Part 1: %d\n", part1Ans)
	fmt.Printf("Answer Part 2: %d\n", part2Ans)
}
