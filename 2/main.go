package main

//import "fmt"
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

	tree := buildDistTree()

	var program string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		program = scanner.Text()
	}

	totalDist := 0
	currPos := 'r'
	for _, r := range program {
		totalDist = totalDist + tree[currPos][r]
		currPos = r
	}

	fmt.Printf("Total distance: %d\n", totalDist)
}

func buildDistTree() map[rune]map[rune]int {
	startPositions := []rune{'r', 'o', 'y', 'g', 'b', 'v'}

	tree := map[rune]map[rune]int{}
	max := len(startPositions)
	for i, v := range startPositions {
		tree[v] = map[rune]int{}

		for j := range len(startPositions) {
			dist := j - i

			if dist == 0 {
				dist = max
			}

			if dist < 0 {
				dist = max + dist
			}

			tree[v][startPositions[j]] = dist
		}
	}

	return tree
}
