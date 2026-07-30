package main

import (
	"slices"
)

func solvePart1(ranges []IDRange, ids []int) int {
	found := 0
	for _, id := range ids {
		for _, idRange := range ranges {
			if idRange.isInIDRange(id) {
				found++
				break
			}
		}
	}
	return found
}

func solvePart2(ranges []IDRange) int {
	freshIDs := 0
	finalRanges := []IDRange{}
	sortedRanges := slices.Clone(ranges)
	slices.SortFunc(sortedRanges, cmpRanges)

	overlapped := sortedRanges[0]

	for i := 1; i < len(sortedRanges); i++ {
		current := sortedRanges[i]

		if current.overlaps(overlapped) {
			overlapped = combineRanges(overlapped, current)
		} else {
			finalRanges = append(finalRanges, overlapped)
			overlapped = current
		}

	}
	finalRanges = append(finalRanges, overlapped)

	for _, idRange := range finalRanges {
		freshIDs += idRange.end - idRange.start + 1
	}
	return freshIDs
}
