package main

import (
	"flag"
	"fmt"
	"log"
)

func main() {
	file := flag.String("file", "input.txt", "use final input or example one")
	flag.Parse()

	ranges, ids, err := readInput(*file)

	if err != nil {
		log.Fatal(err)
	}

	ansPart1 := solvePart1(ranges, ids)
	ansPart2 := solvePart2(ranges)
	fmt.Printf("Answer Part 1: %d\n", ansPart1)
	fmt.Printf("Answer Part 2: %d\n", ansPart2)
}
