package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const tree = '#'

func main() {
	forest := readFile("day03/gold/input.txt")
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

	for i := 1; i < N; i++ {
		vec := getVectors(i)
		for _, v := range vec {
			vy, vx := v[0], v[1]
			if x+vx < N && y+vy < N && x+vy < N && y-vx >= 0 && x+vx+vy < N && y+vy-vx >= 0 && y+vy-vx < N {
				if (*forest)[x+vx][y+vy] == tree && (*forest)[x+vy][y-vx] == tree && (*forest)[x+vx+vy][y+vy-vx] == tree {
					squares++
				}
			}
		}
	}

	return squares
}

func getVectors(l int) [][]int {
	a, b := l, 0
	vectors := [][]int{}
	for a > 0 {
		c := []int{a, b}
		vectors = append(vectors, c)
		a--
		b++
	}

	return vectors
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
