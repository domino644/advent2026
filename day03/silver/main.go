package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const tree = '#'

func main() {
	forest := readFile("day03/silver/input.txt")

	printForest(forest)

	squares := solve(&forest)

	fmt.Println(squares)
}

func solve(forest *[][]rune) int {
	squares := 0

	for i, row := range *forest {
		for j := range row {
			squares += countSquares(forest, i, j)
		}
	}

	return squares
}

func countSquares(forest *[][]rune, x, y int) int {
	squares := 0
	N := len(*forest)

	if (*forest)[x][y] != tree {
		return 0
	}

	for i := 1; x+i < N && y+i < N; i++ {
		if (*forest)[x][y+i] == tree && (*forest)[x+i][y] == tree && (*forest)[x+i][y+i] == tree {
			squares++
		}
	}

	return squares
}

func readFile(name string) [][]rune {
	f, err := os.Open(name)

	if err != nil {
		log.Panicln(err)
	}

	scanner := bufio.NewScanner(f)

	forest := [][]rune{}

	for scanner.Scan() {
		text := scanner.Text()
		runes := []rune(text)
		forest = append(forest, runes)
	}

	if err := scanner.Err(); err != nil {
		log.Panicln(err)
	}

	return forest
}

func printForest(forest [][]rune) {
	for _, row := range forest {
		for _, ch := range row {
			fmt.Printf("%c", ch)
		}
		fmt.Println()
	}
}
