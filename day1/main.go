package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Entry struct {
	Value int
	Count int
}

func multiplyEntries(entries []Entry) int {
	solution := 1

	for _, entry := range entries {
		solution *= entry.Value
	}

	return solution
}

func main() {
	start := time.Now()

	defer func() {
		fmt.Println("Execution time:", time.Since(start))
	}()

	data, err := os.ReadFile("day1/input.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	lines := strings.Fields(string(data))

	unique := make(map[int]int)

	for _, line := range lines {
		num, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("Error converting to integer:", err)
			return
		}
		unique[num]++
	}

	entries := make([]Entry, 0, len(unique))
	for value, count := range unique {
		entries = append(entries, Entry{Value: value, Count: count})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Count > entries[j].Count
	})

	top3 := entries[:min(3, len(entries))]
	bot3 := entries[max(0, len(entries)-3):]

	fmt.Println("Top 3:", multiplyEntries(top3))
	fmt.Println("Bottom 3:", multiplyEntries(bot3))
}
