package main

import (
	"bufio"
	"os"
)

func buildGrid(filename string) ([][]rune, error) {
	file, err := os.Open(filename)
	if err != nil {
		return [][]rune{}, err
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	grid := [][]rune{}
	for scanner.Scan() {
		line := scanner.Text()
		row := make([]rune, len(line))

		for i, char := range line {
			row[i] = char
		}

		grid = append(grid, row)
	}

	if scanner.Err() != nil {
		return [][]rune{}, scanner.Err()
	}

	return grid, nil
}
