package main

import (
	"flag"
	"fmt"
	"log"
)

func main() {
	inputFlag := flag.String("input", "prod", "specifies if the file to use is the test input, or the real input")
	flag.Parse()

	filepath, err := defineInput(*inputFlag)
	if err != nil {
		log.Fatal(err)
	}

	rotations, err := buildRotationsSlice(filepath)
	if err != nil {
		log.Fatal(err)
	}

	//part1ans := part1(rotations)
	//fmt.Println(part1ans)
	part2ans := part2(rotations)
	fmt.Println(part2ans)
}
