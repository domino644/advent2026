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
	actions := readFile("day05/gold/input.txt")
	functions := extractActions(actions)
	output := solve(functions)

	fmt.Println(output)
}

func solve(functions []func(s int) int) int {
	set := make(map[int]int)
	prev := 0
	set[0] = 1
	for i := range functions {
		rek(i, prev, &set, &functions)
	}

	output := 0
	for k := range set {
		output += k
	}

	return output
}

func rek(i, prev int, set *map[int]int, functions *[]func(s int) int) {
	f := (*functions)[i]
	next := f(prev)

	if next == prev {
		return
	}

	_, ok := (*set)[next]

	if ok {
		return
	}

	if !ok {
		(*set)[next] = 1
	}

	for i := range *functions {
		rek(i, next, set, functions)
	}
}

func extractActions(actions []string) [](func(s int) int) {
	output := [](func(s int) int){}

	for _, act := range actions {
		if strings.Contains(act, "bksp") {
			output = append(output, func(s int) int {
				return bksp(s)
			})
			continue
		}
		if strings.Contains(act, "oct") {
			output = append(output, func(s int) int {
				return oct(s)
			})
			continue
		}
		if strings.Contains(act, "->") {
			nums := strings.Split(act, "->")
			a, b := nums[0][1:], nums[1][:len(nums[1])-1]
			ai, err := strconv.Atoi(a)
			if err != nil {
				log.Panicln(err)
			}

			bi, err := strconv.Atoi(b)
			if err != nil {
				log.Panicln(err)
			}

			output = append(output, func(s int) int {
				return replace(s, ai, bi)
			})
			continue
		}
		if strings.Contains(act, "/") {
			a := strings.ReplaceAll(strings.Split(act, "/")[1], "]", "")
			ai, err := strconv.Atoi(a)
			if err != nil {
				log.Panicln(err)
			}

			output = append(output, func(s int) int {
				return div(s, ai)
			})

			continue
		}
		if strings.Contains(act, "*") {
			a := strings.ReplaceAll(strings.Split(act, "*")[1], "]", "")
			ai, err := strconv.Atoi(a)
			if err != nil {
				log.Panicln(err)
			}

			output = append(output, func(s int) int {
				return mul(s, ai)
			})

			continue
		}

		a := strings.ReplaceAll(act, "]", "")
		a = strings.ReplaceAll(a, "[", "")
		ai, err := strconv.Atoi(a)
		if err != nil {
			log.Panicln(err)
		}

		output = append(output, func(s int) int {
			return add(s, ai)
		})

	}

	return output
}

func add(s, a int) int {
	if s == 0 {
		return a
	}

	conc := strconv.Itoa(s) + strconv.Itoa(a)
	output, err := strconv.Atoi(conc)

	if err != nil {
		log.Panicln(err)
	}

	if output > 9999 {
		return s
	}

	return output
}

func mul(s, a int) int {
	if s*a > 9999 {
		return s
	}
	return s * a
}

func div(s, a int) int {
	return s / a
}

func replace(s, a, b int) int {
	ss := strconv.Itoa(s)
	as := strconv.Itoa(a)
	bs := strconv.Itoa(b)

	output, err := strconv.Atoi(strings.ReplaceAll(ss, as, bs))
	if err != nil {
		log.Panicln(err)
	}

	return output
}

func oct(s int) int {
	if s == 0 {
		return s
	}
	octal := ""
	for s > 0 {
		remainder := s % 8
		octal = fmt.Sprintf("%d%s", remainder, octal)
		s = s / 8
	}

	output, err := strconv.Atoi(octal)

	if err != nil {
		log.Panicln(err)
	}

	if output > 9999 {
		return s
	}

	return output
}

func bksp(s int) int {
	ss := strconv.Itoa(s)
	if len(ss) == 1 {
		return 0
	}

	output, err := strconv.Atoi(ss[:len(ss)-1])
	if err != nil {
		log.Panicln(err)
	}
	return output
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
		output = strings.Split(text, " ")
	}

	if err := scanner.Err(); err != nil {
		log.Panicln(err)
	}

	return output
}
