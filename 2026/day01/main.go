package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func solvePartOne(input string) (int64, error) {
	counts := make(map[int64]int)
	for _, field := range strings.Fields(input) {
		id, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("parse ID %q: %w", field, err)
		}
		counts[id]++
	}

	type frequency struct {
		id    int64
		count int
	}
	frequencies := make([]frequency, 0, len(counts))
	for id, count := range counts {
		frequencies = append(frequencies, frequency{id: id, count: count})
	}
	if len(frequencies) < 3 {
		return 0, fmt.Errorf("need at least three distinct IDs, got %d", len(frequencies))
	}

	sort.Slice(frequencies, func(i, j int) bool {
		if frequencies[i].count != frequencies[j].count {
			return frequencies[i].count > frequencies[j].count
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

	answer, err := solvePartOne(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "solve puzzle: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Answer:", answer)
}
