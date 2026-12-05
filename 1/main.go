package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	f, err := os.Open("./input.lst")

	if err != nil {
		fmt.Printf("failed: err %v\n", err)
		os.Exit(1)
	}

	inventory := map[int]int{}
	scanner := bufio.NewScanner(f)
	
	for scanner.Scan() {
		n, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))

		if err != nil {
			fmt.Printf("Failed scanning: err %v\n", err)
		}

		if _, ok := inventory[n]; ok {
			inventory[n]++
		} else {
			inventory[n] = 1
		}
	}

	a, b, c := topThree(inventory)
	fmt.Printf("TOP: a: %d, b: %d, c: %d, mul: %d\n", a, b, c, a*b*c)

	a, b, c = lowerThree(inventory)
	fmt.Printf("LOW: a: %d, b: %d, c: %d, mul: %d\n", a, b, c, a*b*c)
}

func lowerThree(inventory map[int]int) (int, int, int) {

	type invTuple struct {
		id int
		count int
	}

	i := make([]invTuple, 0, len(inventory))
	for k, v := range inventory {
		i = append(i, invTuple{id: k, count: v})
	}

	slices.SortFunc(i, func(i, j invTuple) int {
		// Inverse the comparison because we want them sorted from higher to lower.
		cDiff := i.count - j.count

		if cDiff != 0 {
			return cDiff
		}

		// Tie breaker
		idDiff := i.id - j.id 
		return idDiff
	})

	return i[0].id, i[1].id, i[2].id
}

func topThree(inventory map[int]int) (int, int, int) {

	type invTuple struct {
		id int
		count int
	}

	i := make([]invTuple, 0, len(inventory))
	for k, v := range inventory {
		i = append(i, invTuple{id: k, count: v})
	}

	slices.SortFunc(i, func(i, j invTuple) int {
		// Inverse the comparison because we want them sorted from higher to lower.
		cDiff := j.count - i.count

		if cDiff != 0 {
			return cDiff
		}

		// Tie breaker
		idDiff := j.id - i.id 
		return idDiff
	})

	return i[0].id, i[1].id, i[2].id
}
