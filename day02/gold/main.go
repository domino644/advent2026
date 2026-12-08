package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const patternLen int = 6

var positions = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var indexes = map[int]rune{
	0: 'r',
	1: 'o',
	2: 'y',
	3: 'g',
	4: 'b',
	5: 'v',
}

func main() {
	program := readProgram("day02/gold/input.txt")
	insMap := countInstructions(program)
	steps := solve(insMap)

	fmt.Printf("Steps: %v\n", steps)
}

func solve(insMap map[rune]int) int {
	ins := 'r'
	nextIns := ins
	steps := 0

	for {
		if len(insMap) == 0 {
			break
		}
		for {
			count, ok := insMap[nextIns]
			if !ok {
				nextIns = indexes[mod((positions[nextIns]-1), patternLen)]
			} else {
				insMap[nextIns] = count - 1
				if count == 0 {
					delete(insMap, nextIns)
					break
				}
				steps += distance(ins, nextIns)
				ins = nextIns
				break
			}
		}
		nextIns = ins
	}

	return steps
}

func mod(a, b int) int {
	return (a%b + b) % b
}

func distance(a, b rune) int {
	currPos, nextPos := positions[a], positions[b]
	if currPos < nextPos {
		return nextPos - currPos
	} else {
		return patternLen - currPos + nextPos
	}
}

func countInstructions(program string) map[rune]int {
	counter := map[rune]int{}

	for _, ch := range program {
		count, ok := counter[ch]
		if !ok {
			counter[ch] = 1
		} else {
			counter[ch] = count + 1
		}
	}

	return counter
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
