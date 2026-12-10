package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const (
	obstruction = '#'
	damaged     = '.'
)

// up, right, down, left
var tileMap = map[rune][4]int{
	'|': {1, 0, 1, 0},
	'-': {0, 1, 0, 1},
	'F': {0, 1, 1, 0},
	'7': {0, 0, 1, 1},
	'L': {1, 1, 0, 0},
	'J': {1, 0, 0, 1},
}

var moveMap = map[[4]int]rune{
	{1, 0, 1, 0}: '|',
	{0, 1, 0, 1}: '-',
	{0, 1, 1, 0}: 'F',
	{0, 0, 1, 1}: '7',
	{1, 1, 0, 0}: 'L',
	{1, 0, 0, 1}: 'J',
}

// | takes 2 microseconds to print.
// - takes 3 microseconds to print.
// F takes 5 microseconds to print.
// 7 takes 7 microseconds to print.
// L takes 11 microseconds to print.
// J takes 13 microseconds to print.
var costMap = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func main() {
	name := "day09/silver/input.txt"
	board := readFile(name)

	cost := solve(&board)
	printBoard(board)
	fmt.Println(cost)
}

func solve(board *[][]rune) int {
	for deduce(board) {
	}
	output := 0
	for i, row := range *board {
		for j := range row {
			if cost, ok := costMap[(*board)[i][j]]; ok {
				positionFactor := 1 + i + 1000*j
				output += positionFactor * cost
			}
		}
	}
	return output
}

func deduce(board *[][]rune) bool {
	changed := false

	for i, row := range *board {
		for j := range row {
			if row[j] != damaged {
				continue
			}

			tmp := [4]int{0, 0, 0, 0}
			if canMove(board, i, j, i-1, j, false) {
				tmp[0] = 1
			}
			if canMove(board, i, j, i, j+1, false) {
				tmp[1] = 1
			}
			if canMove(board, i, j, i+1, j, false) {
				tmp[2] = 1
			}
			if canMove(board, i, j, i, j-1, false) {
				tmp[3] = 1
			}

			if tile, ok := moveMap[tmp]; ok {
				(*board)[i][j] = tile
				changed = true
				continue
			}

			if canMove(board, i, j, i-1, j, true) {
				tmp[0] = 1
			}
			if canMove(board, i, j, i, j+1, true) {
				tmp[1] = 1
			}
			if canMove(board, i, j, i+1, j, true) {
				tmp[2] = 1
			}
			if canMove(board, i, j, i, j-1, true) {
				tmp[3] = 1
			}

			if tile, ok := moveMap[tmp]; ok {
				(*board)[i][j] = tile
				changed = true
				continue
			}

		}
	}

	return changed
}

func canMove(board *[][]rune, sourceX, sourceY, targetX, targetY int, withDamaged bool) bool {
	height, width := len(*board), len((*board)[0])

	if !(0 <= targetX && targetX < height && 0 <= targetY && targetY < width) {
		return false
	}

	target := (*board)[targetX][targetY]

	vx, vy := targetX-sourceX, targetY-sourceY

	if target == obstruction {
		return false
	}

	if target == damaged && withDamaged {
		return true
	}

	targetMoves := tileMap[target]

	if vx == 1 && targetMoves[0] == 1 {
		return true
	}

	if vx == -1 && targetMoves[2] == 1 {
		return true
	}

	if vy == 1 && targetMoves[3] == 1 {
		return true
	}

	if vy == -1 && targetMoves[1] == 1 {
		return true
	}

	return false
}

func readFile(name string) [][]rune {
	f, err := os.Open(name)

	if err != nil {
		log.Panicln(err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	board := [][]rune{}

	for scanner.Scan() {
		row := []rune(scanner.Text())
		board = append(board, row)
	}

	if err := scanner.Err(); err != nil {
		log.Panicln(err)
	}

	return board
}

func printBoard(board [][]rune) {
	for _, row := range board {
		for _, ch := range row {
			fmt.Printf("%c", ch)
		}
		fmt.Println()
	}
}
