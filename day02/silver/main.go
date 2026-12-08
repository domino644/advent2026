package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

var positions = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

const patternLen int = 6

func main() {
	program := readProgram("day02/silver/input.txt")
	steps := solve(program)
	fmt.Printf("Steps: %v\n", steps)
}

func solve(program string) int {
	pos, steps := 0, 0
	for _, ch := range program {
		nextPos := positions[ch]
		if nextPos > pos {
			steps += nextPos - pos
		} else {
			steps += patternLen - pos + nextPos
		}
		pos = nextPos
	}

	return steps

}

func readProgram(name string) string {
	f, err := os.Open(name)
	if err != nil {
		log.Panicln(err)
	}

	output := ""

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		text := scanner.Text()
		output += text
	}

	if err := scanner.Err(); err != nil {
		log.Panicln(err)
	}

	return output
}
