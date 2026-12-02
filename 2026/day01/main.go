package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type idFrequency struct {
	id    int64
	count int
}

func parseIDFrequencies(input string) ([]idFrequency, error) {
	counts := make(map[int64]int)
	for _, field := range strings.Fields(input) {
		id, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse ID %q: %w", field, err)
		}
		counts[id]++
	}

	frequencies := make([]idFrequency, 0, len(counts))
	for id, count := range counts {
		frequencies = append(frequencies, idFrequency{id: id, count: count})
	}
	if len(frequencies) < 3 {
		return nil, fmt.Errorf("need at least three distinct IDs, got %d", len(frequencies))
	}

	return frequencies, nil
}

func solvePartOne(input string) (int64, error) {
	frequencies, err := parseIDFrequencies(input)
	if err != nil {
		return 0, err
	}

	sort.Slice(frequencies, func(i, j int) bool {
		if frequencies[i].count != frequencies[j].count {
			return frequencies[i].count > frequencies[j].count
		}
		return frequencies[i].id < frequencies[j].id
	})

	return frequencies[0].id * frequencies[1].id * frequencies[2].id, nil
}

func solvePartTwo(input string) (int64, error) {
	frequencies, err := parseIDFrequencies(input)
	if err != nil {
		return 0, err
	}

	sort.Slice(frequencies, func(i, j int) bool {
		if frequencies[i].count != frequencies[j].count {
			return frequencies[i].count < frequencies[j].count
		}
		return frequencies[i].id < frequencies[j].id
	})

	return frequencies[0].id * frequencies[1].id * frequencies[2].id, nil
}

func main() {
	inputPath := "input.txt"
	if len(os.Args) > 1 {
		inputPath = os.Args[1]
	}

	data, err := os.ReadFile(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %s: %v\n", inputPath, err)
		os.Exit(1)
	}

	input := strings.TrimSpace(string(data))

	partOne, err := solvePartOne(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "solve puzzle: %v\n", err)
		os.Exit(1)
	}

	partTwo, err := solvePartTwo(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "solve puzzle: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Part 1:", partOne)
	fmt.Println("Part 2:", partTwo)
}
