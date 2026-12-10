package main

import (
	"bufio"
	"fmt"
	"os"
)


func main() {

	forest := loadMap()
	//printMap(forest)
	squares := countSquares(forest)
	fmt.Println(squares)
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

func printMap(m [][]rune) {
	for _, r := range m {
		for _, c := range r {
			fmt.Printf("%c", c)
		}
		fmt.Println()
	}
}

func countSquares(m [][]rune) int {
	squares := 0
	size_col := len(m)

	for ri, r := range m {

		for ci, c := range r {
	
			if c == '#' {
				size_row := len(r)

				for cci := ci + 1; cci < size_row; cci++ {
					cc := r[cci]

					if cc == '#' {
						dist := cci - ci
						
						row_index := ri+dist
						if row_index < size_col {
							if m[ri][ci] == '#' && 
								 m[ri][cci] == '#' && 
								 m[row_index][ci] == '#' && 
								 m[row_index][cci] == '#' {

								 squares++
							}
						}
					}
				}
			}
		}
	}

	return squares
}
