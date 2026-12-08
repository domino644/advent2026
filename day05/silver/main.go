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
	actions := readFile("day05/silver/input.txt")
	functions := extractActions(actions)
	output := solve(functions)

	fmt.Println(output)
}

func solve(functions []func(s int) int) int {
	set := make(map[int]int)
	variations := variations(len(functions))

	for _, v := range variations {
		f1, f2, f3 := functions[v[0]], functions[v[1]], functions[v[2]]

		n := f3(f2(f1(0)))
		_, ok := set[n]
		if !ok {
			set[n] = 1
		}
	}

	output := 0
	for k := range set {
		output += k
	}

	return output
}

func variations(n int) [][]int {
	output := [][]int{}
	for x := range n {
		for y := range n {
			for z := range n {
				output = append(output, []int{x, y, z})
			}
		}
	}
	return output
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

	return output
}

func mul(s, a int) int {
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
