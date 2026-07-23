package main

import (
	"strconv"
	"strings"
)

func solvePart1(banks [][]int) (int, error) {
	maxJoltage := 0
	for _, bank := range banks {
		maxBank := bank[0]
		maxIndex := 0

		for i := 0; i < len(bank)-1; i++ {
			if bank[i] > maxBank {
				maxBank = bank[i]
				maxIndex = i
			}
		}

		secondMax := bank[maxIndex+1]
		for i := maxIndex + 1; i < len(bank); i++ {
			if bank[i] > secondMax {
				secondMax = bank[i]
			}
		}
		strJoltage := strconv.Itoa(maxBank) + strconv.Itoa(secondMax)

		joltage, err := strconv.Atoi(strJoltage)
		if err != nil {
			return 0, err
		}
		maxJoltage += joltage
	}

	return maxJoltage, nil
}

func solvePart2(banks [][]int) (int, error) {
	maxJoltage := 0
	var builder strings.Builder

	for _, bank := range banks {
		maxIndex := 0
		maxBank := bank[maxIndex]
		n := 12
		for len(builder.String()) < 12 {
			for i := maxIndex + 1; i <= len(bank)-n; i++ {
				if bank[i] > maxBank {
					maxBank = bank[i]
					maxIndex = i
				}
			}
			builder.WriteString(strconv.Itoa(maxBank))
			if maxIndex+1 < len(bank) {
				maxIndex++
			}
			maxBank = bank[maxIndex]
			n--
		}
		joltage, err := strconv.Atoi(builder.String())
		if err != nil {
			return 0, err
		}
		maxJoltage += joltage
		builder.Reset()
	}

	return maxJoltage, nil
}
