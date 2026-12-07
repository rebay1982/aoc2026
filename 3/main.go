package main

import (
	"bufio"
	"fmt"
	"os"
)


func main() {

	forest := loadMap()

	for _, v := range forest {
		for _, w := range v {
			fmt.Printf("%c", w)
		}

		fmt.Println()
	}
}

func loadMap() [][]rune {
	runeMap := [][]rune{}
	
	f, err := os.Open("./input.txt")

	if err != nil {
		fmt.Printf("failed: err %v\n", err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		row := []rune(scanner.Text())
		runeMap = append(runeMap, row)
	}

	return runeMap
}
