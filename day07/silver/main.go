package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Direct struct {
	id   string
	x, y int
}

type Relative struct {
	id         string
	relativeId string
	vx, vy     int
}

type Between struct {
	id                   string
	relativeA, relativeB string
}

func main() {
	d, r, b := readFile("day07/silver/input.txt")
	target := "SHOVEL"
	x, y := solve(d, r, b, target)
	fmt.Printf("%d,%d\n", x, y)
}

func solve(dir []Direct, rel []Relative, bet []Between, target string) (int, int) {
	known := make(map[string][2]int)
	for _, d := range dir {
		known[d.id] = [2]int{d.x, d.y}
	}

	for {

		for _, r := range rel {
			if _, ok := known[r.id]; !ok {
				if relCoords, ok := known[r.relativeId]; ok {
					known[r.id] = [2]int{relCoords[0] + r.vx, relCoords[1] + r.vy}
				}
			}
		}

		for _, b := range bet {
			if _, okR := known[b.id]; !okR {
				if relACoords, okA := known[b.relativeA]; okA {
					if relBCoords, okB := known[b.relativeB]; okB {
						known[b.id] = [2]int{(relACoords[0] + relBCoords[0]) / 2, (relACoords[1] + relBCoords[1]) / 2}
					}
				}
			}
		}

		if t, ok := known[target]; ok {
			return t[0], t[1]
		}
	}
}

func readFile(name string) ([]Direct, []Relative, []Between) {
	f, err := os.Open(name)

	if err != nil {
		log.Panicln(err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	d := []Direct{}
	r := []Relative{}
	b := []Between{}

	for scanner.Scan() {
		text := scanner.Text()
		if strings.Contains(text, " is at ") {
			parts := strings.Split(text, " is at ")
			id := parts[0]
			coords := strings.Split(parts[1], ",")
			x, err := strconv.Atoi(coords[0])
			if err != nil {
				log.Panicln(err)
			}
			y, err := strconv.Atoi(coords[1])
			if err != nil {
				log.Panicln(err)
			}
			d = append(d, Direct{id: id, x: x, y: y})
		} else if strings.Contains(text, " is between ") {
			parts := strings.Split(text, " is between ")
			id := parts[0]
			relIds := strings.Split(parts[1], " and ")
			b = append(b, Between{id: id, relativeA: relIds[0], relativeB: relIds[1]})
		} else {
			parts := strings.Split(text, " is ")
			id := parts[0]
			info := strings.Split(parts[1], " from ")
			coords := strings.Split(info[0], ",")
			vx, err := strconv.Atoi(coords[0])
			if err != nil {
				log.Panicln(err)
			}
			vy, err := strconv.Atoi(coords[1])
			if err != nil {
				log.Panicln(err)
			}
			relId := info[1]

			r = append(r, Relative{id: id, relativeId: relId, vx: vx, vy: vy})
		}
	}

	if err := scanner.Err(); err != nil {
		log.Panicln(err)
	}

	return d, r, b
}
