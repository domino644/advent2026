package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

func main() {
	name := "day11/silver/input.txt"
	instructions, n := readFile(name)
	acc := 2026
	output := 0
	routinesNum := runtime.NumCPU()

	fmt.Println(n)

	wg := sync.WaitGroup{}
	wg.Add(routinesNum)

	for i := range routinesNum {
		go job(-n+i, routinesNum, n, acc, &instructions, &output, &wg)
	}

	wg.Wait()

	fmt.Println(output)
}

func job(start, step, n, acc int, instructions *[]func(acc int) int, output *int, wg *sync.WaitGroup) {
	for start < n {
		if solve(*instructions, start)-acc == 0 {
			(*output)++
		}
		start += step
	}
	(*wg).Done()
}

func solve(instructions []func(acc int) int, acc int) int {
	for _, ins := range instructions {
		after := ins(acc)
		acc = after
	}
	return acc
}

func add(x, acc int, iff bool) int {
	if iff {
		return x + acc
	} else {
		return acc
	}
}

func subLeft(acc, x int, iff bool) int {
	if iff {
		return acc - x
	} else {
		return acc
	}
}

func subRight(x, acc int, iff bool) int {
	if iff {
		return x - acc
	} else {
		return acc
	}
}
func greater(acc, x int) bool {
	return acc > x
}

func less(acc, x int) bool {
	return acc < x
}

func readFile(name string) ([]func(acc int) int, int) {
	f, err := os.Open(name)

	if err != nil {
		log.Panicln(err)
	}

	scanner := bufio.NewScanner(f)
	instructions := []func(acc int) int{}

	biggest := -math.MaxInt

	for scanner.Scan() {
		text := scanner.Text()
		text, _ = strings.CutPrefix(text, "acc = ")

		parts := strings.Split(text, " ")

		for _, p := range parts {
			x, err := strconv.Atoi(p)
			if err == nil {
				if biggest < abs(x) {
					biggest = abs(x)
				}
			}
		}

		if strings.Contains(text, "if") {
			parts := strings.Split(text, " if ")
			var op func(acc int, iff bool) int
			if strings.Contains(parts[0], "+") {
				op = parseAdd(parts[0])
			} else {
				op = parseSub(parts[0])
			}
			iff := parseIf(parts[1])
			instructions = append(instructions, func(acc int) int {
				return op(acc, iff(acc))
			})
		} else if strings.Contains(text, "+") {
			instructions = append(instructions, func(acc int) int {
				return parseAdd(text)(acc, true)
			})
		} else if strings.Contains(text, "-") {
			instructions = append(instructions, func(acc int) int {
				return parseSub(text)(acc, true)
			})
		}
	}

	if err := scanner.Err(); err != nil {
		log.Panicln(err)
	}

	return instructions, biggest
}

func parseIf(text string) func(acc int) bool {
	if strings.Contains(text, "<") {
		parts := strings.Split(text, " < ")
		x, err := strconv.Atoi(parts[1])
		if err != nil {
			log.Panicln(err)
		}

		return func(acc int) bool {
			return less(acc, x)
		}
	} else {
		parts := strings.Split(text, " > ")
		x, err := strconv.Atoi(parts[1])
		if err != nil {
			log.Panicln(err)
		}

		return func(acc int) bool {
			return greater(acc, x)
		}
	}
}

func parseAdd(text string) func(acc int, iff bool) int {
	parts := strings.Split(text, " + ")
	x, err := strconv.Atoi(parts[1])
	if err != nil {
		log.Panicln(err)
	}

	return func(acc int, iff bool) int {
		return add(x, acc, iff)
	}
}

func parseSub(text string) func(acc int, iff bool) int {
	parts := strings.Split(text, " - ")
	if parts[0] == "acc" {
		x, err := strconv.Atoi(parts[1])
		if err != nil {
			log.Panicln(err)
		}
		return func(acc int, iff bool) int {
			return subLeft(acc, x, iff)
		}
	} else {
		x, err := strconv.Atoi(parts[0])
		if err != nil {
			log.Panicln(err)
		}
		return func(acc int, iff bool) int {
			return subRight(x, acc, iff)
		}
	}
}

func abs(x int) int {
	if x >= 0 {
		return x
	}

	return -x
}
