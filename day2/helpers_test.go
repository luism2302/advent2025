package main

import "testing"

func TestInvalid(t *testing.T) {
	type testCase struct {
		name string
		id   string
		want bool
	}

	testCases := []testCase{
		{name: "11 true", id: "11", want: true},
		{name: "9 false", id: "9", want: false},
		{name: "999 true", id: "999", want: true},
		{name: "1188511885 true", id: "1188511885", want: true},
		{name: "565656 true", id: "565656", want: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := isInvalid(tc.id)
			if got != tc.want {
				t.Fatalf("wanted %v; but got %v", tc.want, got)
			}
		})
	}
}
