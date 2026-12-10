package main

import (
	"advent-of-code-2026/util"
	"fmt"
	"strings"
)

const path string = "roygbv"

func steps(body string) int {
	var path util.LinkedList = util.LinkedList{}
	path.Append('r')
	path.Append('o')
	path.Append('y')
	path.Append('g')
	path.Append('b')
	path.Append('v')

	// Create a loop now for iterating multiple times over the list
	path.Loop()

	var steps int = 0
	currNode := path.GetHead()
	for _, char := range body {
		// If the string is not in the list, we've reached the end of the input
		if !strings.ContainsRune("roygbv", char) {
			break
		}

		// If they equal each other, we still have to traverse to the next occurrence it's not just zero steps
		if string(currNode.GetChar()) == string(char) {
			currNode = currNode.GetNext()
			steps += 1
		}

		// char = b
		// string(currNode.GetChar()) = r
		// currNode = r
		// r != b
		// step++
		// currNode = Next Node
		// currNode = o
		// char = b
		// o != b
		// step++
		// currNode = Next Node
		// currNode = y
		// char = b
		// y != b
		// step++
		// currNode = Next Node
		// currNode = g
		// char = b
		// g != b
		// step++
		// currNode = Next Node
		// currNode = b
		// char = b
		// b == b
		// Don't step
		// char = o now -> repeat

		for string(currNode.GetChar()) != string(char) {
			steps += 1
			currNode = currNode.GetNext()
		}
	}
	return steps
}

func main() {
	// Get input from adventofcode.com
	body, err := util.GetInput("2")
	if err != nil {
		fmt.Println(err.Error())
	}

	// Steps given input
	numSteps := steps(body)

	// Create a map to count the number of times a command like 'r', 'o', 'y', etc. appears in the program
	var commandMap map[rune]int = make(map[rune]int)
	for _, command := range body {
		commandMap[command] += 1
	}

	// Rebuild the longest path then count the steps
	// We start on red waypoint so using the elves trick it follows
	// Build all r, v, b, o, g, y
	var rstring string = ""
	var vstring string = ""
	var bstring string = ""
	var ostring string = ""
	var ystring string = ""
	for key, value := range commandMap {
		switch key {
		case 'r':
			for range value {
				rstring += string('r')
			}
		case 'o':
			for range value {
				ostring += string('o')

			}
		case 'y':
			for range value {
				ystring += string('y')
			}
		case 'v':
			for range value {
				vstring += string('v')
			}
		case 'b':
			for range value {
				bstring += string('b')
			}
		}
	}

	program := rstring + vstring + bstring + ystring + ostring

	longestSteps := steps(program)

	fmt.Println(numSteps)
	fmt.Println(longestSteps)
}
