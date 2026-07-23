package main

import (
	"flag"
	"fmt"
	"log"
)

func main() {
	file := flag.String("file", "test.txt", "determines if test or real input will be used")
	flag.Parse()

	grid, err := buildGrid(*file)
	if err != nil {
		log.Fatal(err)
	}

	ans1 := solvePart1(grid)
	ans2 := solvePart2(grid)
	fmt.Printf("Answer 1: %d\nAnswer 2: %d\n", ans1, ans2)
}
