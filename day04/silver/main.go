package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	instructions := readFile("day04/silver/input.txt")
	minIns := 0
	for _, ins := range instructions {
		si := shortestInstruction(ins)
		minIns += len(si)
		fmt.Printf("%s %s %d\n", ins, si, len(si))
	}

	fmt.Printf("minimum instructions: %d\n", minIns)
}

func shortestInstruction(barcode string) string {
	N := len(barcode)
	for i := range barcode {
		pattern := barcode[:i+1]
		patternLen := i + 1

		isShortestPattern := true
		for ip, p := range pattern {
			it := ip

			seenChar := p
			if seenChar == '?' {
				seenChar = ' '
			}
			for it < N {
				if barcode[it] != byte(seenChar) && barcode[it] != '?' {
					if seenChar == ' ' {
						seenChar = rune(barcode[it])
					} else {
						isShortestPattern = false
						break
					}

				}
				it += patternLen
			}
			if !isShortestPattern {
				break
			}
		}
		if isShortestPattern {
			return pattern
		}
	}
	return ""
}

func readFile(name string) []string {
	f, err := os.Open(name)

	if err != nil {
		log.Panicln(err)
	}

	scanner := bufio.NewScanner(f)
	output := []string{}

	for scanner.Scan() {
		text := scanner.Text()
		output = append(output, text)
	}

	if err := scanner.Err(); err != nil {
		log.Panicln(err)
	}

	return output
}
