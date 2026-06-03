package main

import "testing"

func TestRotate(t *testing.T) {
	type testCase struct {
		name        string
		startingPos int
		rotation    int
		wantPos     int
		wantTimes   int
	}

	testCases := []testCase{
		{name: "right, no cross", startingPos: 53, rotation: 35, wantPos: 88, wantTimes: 0},
		{name: "left, no cross", startingPos: 80, rotation: -79, wantPos: 1, wantTimes: 0},
		{name: "right, cross", startingPos: 90, rotation: 40, wantPos: 30, wantTimes: 1},
		{name: "left, cross", startingPos: 20, rotation: -39, wantPos: 81, wantTimes: 1},
		{name: "left, cross, multiple times", startingPos: 17, rotation: -599, wantPos: 18, wantTimes: 6},
		{name: "right, cross, starting at 0", startingPos: 0, rotation: 99, wantPos: 99, wantTimes: 0},
		{name: "left, cross multiple times, starting at 0", startingPos: 0, rotation: -599, wantPos: 1, wantTimes: 5},
		{name: "left, cross multiple times, starting at 0, end at 0", startingPos: 0, rotation: -800, wantPos: 0, wantTimes: 8},
		{name: "right, cross multiple times, end at 0", startingPos: 80, rotation: 820, wantPos: 0, wantTimes: 9},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			gotPos, gotTimes := rotate(tc.startingPos, tc.rotation)
			if gotPos != tc.wantPos {
				t.Fatalf("Got position %d; wanted position %d", gotPos, tc.wantPos)
			}
			if gotTimes != tc.wantTimes {
				t.Fatalf("Got times %d; wanted times %d", gotTimes, tc.wantTimes)
			}
		})
	}
}
