package main

import (
	"fmt"
	"os"
	"time"
)

var colorPositions = map[byte]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func main() {
	start := time.Now()

	defer func() {
		fmt.Println("Execution time:", time.Since(start))
	}()

	data, err := os.ReadFile("day2/input.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	fmt.Println("Part 1:", partOne(data))
	fmt.Println("Part 2:", partTwo(data))
}

func partOne(data []byte) int {
	totalDistance := 0
	currentColor := 1

	for _, instruction := range data {
		if targetColor, exists := colorPositions[instruction]; exists {
			totalDistance += calculateDistance(currentColor, targetColor)
			currentColor = targetColor
		}
	}

	return totalDistance
}

func partTwo(data []byte) int {
	remainingColors := make(map[byte]int)
	remainingInstructions := 0

	for _, instruction := range data {
		if _, exists := colorPositions[instruction]; exists {
			remainingColors[instruction]++
			remainingInstructions++
		}
	}

	totalDistance := 0
	currentColor := 1

	for remainingInstructions > 0 {
		bestDistance := 0
		var bestColor byte

		for color, count := range remainingColors {
			if count == 0 {
				continue
			}

			targetColor := colorPositions[color]
			steps := calculateDistance(currentColor, targetColor)

			if steps > bestDistance {
				bestDistance = steps
				bestColor = color
			}
		}

		totalDistance += bestDistance
		currentColor = colorPositions[bestColor]
		remainingColors[bestColor]--
		remainingInstructions--
	}

	return totalDistance
}

func calculateDistance(current, target int) int {
	steps := target - current

	if steps <= 0 {
		steps += 6
	}

	return steps
}
