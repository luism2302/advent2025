package main

func part1(instructions []int) int {
	position := 50
	answer := 0
	for _, rotation := range instructions {
		position, _ = rotate(position, rotation)
		if position == 0 {
			answer++
		}
	}

	return answer
}
