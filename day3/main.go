package main

import (
	"advent-of-code-2026/util"
	"fmt"
	"strings"
)

type Point struct {
	x int
	y int
}

func main() {
	// Get input from adventofcode.com
	body, err := util.GetInput("3")
	if err != nil {
		fmt.Println(err.Error())
	}

	// Create a slice of slices of all of the trees (#) for traversal
	// Create a map of the coordinates for quick lookup on the rest of coords for the square
	var strSlices []string = strings.Split(body, "\n")
	var forestSlices [][]Point
	var forestMap map[Point]string = make(map[Point]string)
	for i := range strSlices {
		forestSlices = append(forestSlices, []Point{})
		for j := range strSlices[i] {
			if strSlices[i][j] == '#' {
				// We found a tree so insert the coordinate into the map and add the point to the slice
				forestMap[Point{i, j}] = string(strSlices[i][j])
				forestSlices[i] = append(forestSlices[i], Point{x: i, y: j})
			}
		}
	}

	// Traverse each slice of trees to look for corresponding coordinates that would make it a square.
	var sqrCount int = 0
	for _, row := range forestSlices {
		// Left is the first point (X,Y) and Right is the second point (X,Y)
		// Take each left and right point combination and create the third and fourth point from the (Y) length
		// Third point should be (leftEdge.x + length, Y) and Fourth point should be (rightEdge.x + length, Y)
		// If the third and fourth point exist in the map, we've found a square!
		// Example: Left Point is (0, 1) and Right Point is (0, 3)
		// Length = 2 (3 - 1)
		// Third point follows (2, 1)
		// Fourth point follow (2, 3)
		// This forms a square if you map it
		for left := 0; left < len(row)-1; left++ {
			for right := left + 1; right < len(row); right++ {
				// Find length of edge to find possible corresponding edge points
				var leftEdge Point = row[left]
				var rightEdge Point = row[right]
				fmt.Println(leftEdge.x, leftEdge.y)
				fmt.Println(rightEdge.x, rightEdge.y)
				var length int = rightEdge.y - leftEdge.y

				fmt.Println("Calculating length of edge: ", length)

				// Create corresponding edge points that would make this a square
				var thirdEdge Point = Point{x: leftEdge.x + length, y: leftEdge.y}
				var fourthEdge Point = Point{x: rightEdge.x + length, y: rightEdge.y}

				fmt.Println(thirdEdge.x, thirdEdge.y)
				fmt.Println(fourthEdge.x, fourthEdge.y)

				// Verify the third and fourth point exist as a tree in the forest map.
				if _, ok := forestMap[thirdEdge]; ok {
					if _, ok := forestMap[fourthEdge]; ok {
						// We found a square!!
						sqrCount++
					}
				}
			}
		}
	}

	fmt.Println(sqrCount)
}
