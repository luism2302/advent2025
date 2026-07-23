package main

import (
	"bufio"
	"os"
	"strconv"
)

func readInput(f string) ([][]int, error) {
	banks := [][]int{}
	file, err := os.Open(f)
	if err != nil {
		return [][]int{}, err
	}

	defer file.Close()
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		bank := make([]int, len(line))
		for i, battery := range line {
			joltage, err := strconv.Atoi(string(battery))
			if err != nil {
				return [][]int{}, err
			}

			bank[i] = joltage
		}
		banks = append(banks, bank)
	}

	if scanner.Err() != nil {
		return [][]int{}, scanner.Err()
	}

	return banks, nil
}
