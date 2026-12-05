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

	t, l := topThree(inventory)
	fmt.Println()
	fmt.Printf("TOP mul: %d\n", t)
	fmt.Printf("LOW mul: %d\n", l)
}

func topThree(inventory map[int]int) (int, int) {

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

	t := 1
	fmt.Println("TOP:")
	for _, inv := range i[:3] {
		fmt.Println(inv.id)

		t = t * inv.id
	}

	fmt.Println()

	l := 1
	fmt.Println("LOW:")
	for  _, inv := range i[len(i)-3:] {
		fmt.Println(inv.id)

		l = l * inv.id
	}

	return t, l
}
