package main

import "testing"

func TestSolvePartOneExample(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`
	got, err := solvePartOne(input)
	if err != nil {
		t.Fatalf("solvePartOne() error = %v", err)
	}
	if got != 186276 {
		t.Fatalf("solvePartOne() = %d, want 186276", got)
	}
}

func TestSolvePartTwoExample(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`
	got, err := solvePartTwo(input)
	if err != nil {
		t.Fatalf("solvePartTwo() error = %v", err)
	}
	if got != 193050 {
		t.Fatalf("solvePartTwo() = %d, want 193050", got)
	}
}

func TestSolvePartOneRejectsInvalidID(t *testing.T) {
	if _, err := solvePartOne("1\nnot-an-ID\n2\n3"); err == nil {
		t.Fatal("solvePartOne() error = nil, want parse error")
	}
}

func TestSolvePartTwoRejectsInvalidID(t *testing.T) {
	if _, err := solvePartTwo("1\nnot-an-ID\n2\n3"); err == nil {
		t.Fatal("solvePartTwo() error = nil, want parse error")
	}
}

func TestSolvePartOneRequiresThreeDistinctIDs(t *testing.T) {
	if _, err := solvePartOne("1\n1\n2\n2"); err == nil {
		t.Fatal("solvePartOne() error = nil, want error for fewer than three distinct IDs")
	}
}

func TestSolvePartTwoRequiresThreeDistinctIDs(t *testing.T) {
	if _, err := solvePartTwo("1\n1\n2\n2"); err == nil {
		t.Fatal("solvePartTwo() error = nil, want error for fewer than three distinct IDs")
	}
}
