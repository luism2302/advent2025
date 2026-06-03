package main

import "fmt"

func part2(instructions []int) int {
	answer := 0
	times := 0
	position := 50

	for _, rotation := range instructions {
		fmt.Println("==================================================================================")
		fmt.Printf("starting rotation at: %d, rotating: %d\n", position, rotation)
		position, times = rotate(position, rotation)
		fmt.Printf("ending position: %d, passed by 0 %d times\n", position, times)
		fmt.Println("==================================================================================")
		answer += times
	}

	return answer
}
