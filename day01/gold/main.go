package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func main() {
	ids := readFile("day01/gold/input.txt")

	result := solve(ids)

	fmt.Printf("Result: %v\n", result)
}

func solve(ids []int) int {
	counter := make(map[int]int)

	for _, id := range ids {
		count, ok := counter[id]
		if !ok {
			counter[id] = 1
			continue
		}
		counter[id] = count + 1
	}

	keys := make([]int, 0, len(counter))

	for key := range counter {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return counter[keys[i]] > counter[keys[j]]
	})
	keysLen := len(keys)

	return keys[keysLen-1] * keys[keysLen-2] * keys[keysLen-3]
}

func readFile(name string) []int {
	f, err := os.Open(name)
	data := []int{}

	if err != nil {
		log.Panicln(err)
	}
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()
		converted, err := strconv.Atoi(line)
		if err != nil {
			log.Panicln(err)
		}
		data = append(data, converted)
	}

	if err := scanner.Err(); err != nil {
		log.Panicln(err)
	}

	return data
}
