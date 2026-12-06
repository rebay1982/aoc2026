package main

import (
	"bufio"
	"fmt"
	"os"
)


func main() {
	f, err := os.Open("./input.txt")

	if err != nil {
		fmt.Printf("failed: err %v\n", err)
		os.Exit(1)
	}


	var program string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		program = scanner.Text()
	}

	totalDist := computeProgramDistance(program)
	fmt.Printf("Total original distance: %d\n", totalDist)

	program = rearrangeProgram(program)
	totalDist = computeProgramDistance(program)
	fmt.Printf("Total new distance: %d\n", totalDist)
}

func computeProgramDistance(program string) int {
	tree := buildDistTree()

	totalDist := 0
	currPos := 'r'
	for _, r := range program {
		totalDist = totalDist + tree[currPos][r]
		currPos = r
	}

	return totalDist
}

func buildDistTree() map[rune]map[rune]int {
	startPositions := []rune{'r', 'o', 'y', 'g', 'b', 'v'}

	tree := map[rune]map[rune]int{}
	max := len(startPositions)
	for i, v := range startPositions {
		tree[v] = map[rune]int{}

		for j := range len(startPositions) {
			dist := j - i

			if dist <= 0 {
				dist = max + dist
			}

			tree[v][startPositions[j]] = dist
		}
	}

	return tree
}

func rearrangeProgram(program string) string {
	type posInfo struct {
		pos rune
		index int
		dist int
	}

	nProg := []rune(program)
	lenProg := len(program)
	tree := buildDistTree()

	currPos := 'r'
	localMax := posInfo{
		pos:  'r',
	}

	for i := 0; i < (lenProg-2); i++ {

		localMax.dist = 0
		localMax.index = i

		for j := (i+1); j < (lenProg); j++ {

			dist := tree[currPos][nProg[j]] 
			if dist > localMax.dist {
				localMax.pos = nProg[j]
				localMax.index = j
				localMax.dist = dist

				// Max yield, quit early.
				if dist == 6 {
					break
				}
			}
		}

		nProg[localMax.index] = nProg[i]
		nProg[i] = localMax.pos
	}

	return string(nProg)
}
