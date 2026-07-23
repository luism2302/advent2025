package main

const roll = '@'

func solvePart1(grid [][]rune) int {
	removable := 0
	for i, row := range grid {
		for j, element := range row {
			adjacentRolls := 0
			if element != roll {
				continue
			}

			hasRight := hasRollRight(grid, i, j)
			hasLeft := hasRollLeft(grid, i, j)
			hasUp := hasRollUp(grid, i, j)
			hasDown := hasRollDown(grid, i, j)
			hasUpRight := hasRollUpRight(grid, i, j)
			hasUpLeft := hasRollUpLeft(grid, i, j)
			hasDownRight := hasRollDownRight(grid, i, j)
			hasDownLeft := hasRollDownLeft(grid, i, j)

			adjacentRolls = hasRight + hasLeft + hasDown + hasUp + hasUpRight + hasUpLeft + hasDownRight + hasDownLeft
			if adjacentRolls < 4 {
				removable++
			}
		}
	}
	return removable
}

func solvePart2(grid [][]rune) int {
	type gridIndex struct {
		i int
		j int
	}

	totalRollsRemoved := 0
	for {
		toRemove := []gridIndex{}
		for i, row := range grid {
			for j, element := range row {
				adjacentRolls := 0
				if element != roll {
					continue
				}

				hasRight := hasRollRight(grid, i, j)
				hasLeft := hasRollLeft(grid, i, j)
				hasUp := hasRollUp(grid, i, j)
				hasDown := hasRollDown(grid, i, j)
				hasUpRight := hasRollUpRight(grid, i, j)
				hasUpLeft := hasRollUpLeft(grid, i, j)
				hasDownRight := hasRollDownRight(grid, i, j)
				hasDownLeft := hasRollDownLeft(grid, i, j)

				adjacentRolls = hasRight + hasLeft + hasDown + hasUp + hasUpRight + hasUpLeft + hasDownRight + hasDownLeft
				if adjacentRolls < 4 {
					toRemove = append(toRemove, gridIndex{i, j})
					totalRollsRemoved++
				}
			}
		}
		if len(toRemove) == 0 {
			break
		}

		for _, indexes := range toRemove {
			grid[indexes.i][indexes.j] = 'x'
		}
	}
	return totalRollsRemoved
}

func hasRollRight(grid [][]rune, i, j int) int {
	if j+1 >= len(grid[i]) {
		return 0
	}

	if grid[i][j+1] == roll {
		return 1
	}

	return 0
}

func hasRollLeft(grid [][]rune, i, j int) int {
	if j-1 < 0 {
		return 0
	}

	if grid[i][j-1] == roll {
		return 1
	}

	return 0
}

func hasRollUp(grid [][]rune, i, j int) int {
	if i-1 < 0 {
		return 0
	}

	if grid[i-1][j] == roll {
		return 1
	}

	return 0
}

func hasRollDown(grid [][]rune, i, j int) int {
	if i+1 >= len(grid) {
		return 0
	}

	if grid[i+1][j] == roll {
		return 1
	}

	return 0
}

func hasRollUpLeft(grid [][]rune, i, j int) int {
	if i-1 < 0 || j-1 < 0 {
		return 0
	}

	if grid[i-1][j-1] == roll {
		return 1
	}

	return 0
}

func hasRollUpRight(grid [][]rune, i, j int) int {
	if i-1 < 0 {
		return 0
	}

	if j+1 >= len(grid[i-1]) {
		return 0
	}

	if grid[i-1][j+1] == roll {
		return 1
	}

	return 0
}

func hasRollDownLeft(grid [][]rune, i, j int) int {
	if i+1 >= len(grid) || j-1 < 0 {
		return 0
	}

	if grid[i+1][j-1] == roll {
		return 1
	}

	return 0
}

func hasRollDownRight(grid [][]rune, i, j int) int {
	if i+1 >= len(grid) {
		return 0
	}
	if j+1 >= len(grid[i+1]) {
		return 0
	}

	if grid[i+1][j+1] == roll {
		return 1
	}

	return 0
}
