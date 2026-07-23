package main

import (
	"flag"
	"fmt"
	"log"
)

func main() {
	file := flag.String("file", "test.txt", "determines if test input or real input will be used")
	flag.Parse()

	banks, err := readInput(*file)
	if err != nil {
		log.Fatal(err)
	}

	ansPart1, err := solvePart1(banks)
	if err != nil {
		log.Fatal(err)
	}

	ansPart2, err := solvePart2(banks)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Answer Part 1: %d\n", ansPart1)
	fmt.Printf("Answer Part 2: %d\n", ansPart2)
}
