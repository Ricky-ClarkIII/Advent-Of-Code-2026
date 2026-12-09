package main

import (
	"cmp"
	"fmt"
	"advent-of-code-2026/util"
	"maps"
	"slices"
)

func main() {
	// Get input from adventofcode.com
	body, err := util.GetInput("1")
	if err != nil {
		fmt.Println(err.Error())
	}

	// Convert input for this day into a slice of int numbers
	numbers, err := util.ParseInts(body)
	if err != nil {
		fmt.Println(err.Error())
	}

	// Create a map to count the number of appearances an ID makes
	var idMap map[int]int = make(map[int]int)
	for _, number := range numbers {
		idMap[number] += 1
	}

	// Find the largest three counts of an ID in the map
	sortedIds := slices.SortedFunc(maps.Keys(idMap), func(a, b int) int {
		return cmp.Compare(idMap[b], idMap[a])
	})

	// Print top 3 ids for part 1
	largestCountTotal := sortedIds[0] * sortedIds[1] * sortedIds[2]

	fmt.Printf("Largest Total Count: %d\n", largestCountTotal)

	// Print last 3 ids for part 2
	length := len(sortedIds)
	smallestCountTotal := sortedIds[length-1] * sortedIds[length-2] * sortedIds[length-3]

	fmt.Printf("Smallest Total Count: %d\n", smallestCountTotal)
}
