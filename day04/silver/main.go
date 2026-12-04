package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strings"
)

func main() {
	instructions := readFile("day04/silver/example.txt")
	minIns := 0
	for _, ins := range instructions {
		si := shortestInstruction(ins)
		minIns += len(si)
		fmt.Printf("%s %s %d\n", ins, si, len(si))
	}
}

func shortestInstruction(barcode string) string {
	N := len(barcode)
	for i := range barcode {
		pattern := putInstructions(barcode, barcode[:i+1])
		patternLen := float64(i + 1)
		r := int(math.Ceil(float64(N) / float64(patternLen)))
		outcome := strings.Repeat(pattern, r)
		if outcome[:N] == barcode {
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

	return output
}
