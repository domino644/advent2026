package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	name := "day08/gold/example.txt"
	seed, pwdLen, pwdStart := readFile(name)

	fmt.Printf("seed: %s, len: %d, start: %d\n", seed, pwdLen, pwdStart)

	fmt.Println(solve(seed, pwdLen, pwdStart))
}

func solve(seed string, pwdLen, pwdStart int) string {
	i := 0
	for len(seed) < pwdLen+pwdStart {
		a := reverse(seed[i : 2*i+1])
		seed = strings.Join([]string{seed, a}, "")
		// fmt.Printf("Step %d: %s\n", i+1, seed)
		i++
	}
	return seed[pwdStart-1 : pwdStart-1+pwdLen]
}

func reverse(s string) (result string) {
	for _, v := range s {
		result = string(v) + result
	}
	return
}

func readFile(name string) (string, int, int) {
	f, err := os.Open(name)
	if err != nil {
		log.Panicln(err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	var seed string
	var pwdLen, pwdStart int

	for scanner.Scan() {
		text := scanner.Text()
		if strings.Contains(text, "Seed: ") {
			seed = strings.Split(text, "Seed: ")[1]
		} else if strings.Contains(text, "Password start: ") {
			pwdStart, err = strconv.Atoi(strings.Split(text, "Password start: ")[1])

			if err != nil {
				log.Panicln(err)
			}

		} else if strings.Contains(text, "Password length: ") {
			pwdLen, err = strconv.Atoi(strings.Split(text, "Password length: ")[1])

			if err != nil {
				log.Panicln(err)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Panicln(err)
	}

	return seed, pwdLen, pwdStart + 100000000000000
}
