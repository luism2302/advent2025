package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func buildRotationsSlice(filepath string) ([]int, error) {
	file, err := os.Open(filepath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	rotations := []int{}

	for scanner.Scan() {
		parsedRotation, err := parseRotation(scanner.Text())
		if err != nil {
			return []int{}, err
		}

		rotations = append(rotations, parsedRotation)
	}
	if err := scanner.Err(); err != nil {
		return []int{}, err
	}

	return rotations, nil
}

func defineInput(flag string) (string, error) {
	switch flag {
	case "prod":
		return "input.txt", nil
	case "test":
		return "sample_input.txt", nil
	default:
		return "", fmt.Errorf("error: unsupported value for input flag: %s", flag)
	}
}

func parseRotation(rotation string) (int, error) {
	direction := rotation[0]
	value, err := strconv.Atoi(rotation[1:])
	if err != nil {
		return 0, fmt.Errorf("error: couldn't parse rotation %s", rotation)
	}

	switch direction {
	case 'L':
		return value * -1, nil
	case 'R':
		return value, nil
	default:
		return 0, fmt.Errorf("error: couldn't parse rotation %s", rotation)
	}
}

func rotate(currentPosition, rotation int) (int, int) {
	timesPassed0 := rotation / 100
	if timesPassed0 < 0 {
		timesPassed0 *= -1
	}
	normalizedRotation := rotation % 100

	newPos := currentPosition + normalizedRotation
	if newPos == 0 && currentPosition != 0 {
		timesPassed0++
	} else if newPos < 0 {
		newPos = 100 + newPos
		if currentPosition != 0 {
			timesPassed0++
		}
	} else if newPos > 99 {
		newPos = newPos % 100
		timesPassed0++
	}

	return newPos, timesPassed0
}
