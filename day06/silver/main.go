package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

// 4--9--2
// |  |  |
// 1--6--5
// |  |  |
// 3--8--7

type Queue struct {
	items []int
}

func (s *Queue) Add(a int) {
	s.items = append(s.items, a)
}

func (s *Queue) Pop() int {
	output := s.items[0]

	s.items = s.items[1:]

	return output
}

func (s Queue) Empty() bool {
	return len(s.items) == 0
}

func main() {
	g := readFile("day06/silver/example.txt")
	fillGraph(&g)
	fmt.Println(g)
	center := solve(g)
	fmt.Println(center)
}

func solve(g map[int][]int) int {
	corners := make([]int, 4)
	i := 0
	for u, neighbours := range g {
		if len(neighbours) == 2 {
			corners[i] = u
			i++
		}
	}

	distX := bfs(g, corners[0])
	closest := math.MaxInt
	closestCorner := -1
	for i := 1; i < 4; i++ {
		if distX[corners[i]] < closest {
			closest = distX[corners[i]]
			closestCorner = corners[i]
		}
	}

	distY := bfs(g, closestCorner)

	coords := make(map[int][]int)
	for i := range g {
		coords[i] = []int{distX[i], distY[i]}
	}

	rowMap := make(map[int][]int)

	smallestSum := math.MaxInt

	for i, co := range coords {
		sum := co[0] + co[1]
		if smallestSum > sum {
			smallestSum = sum
		}
		vs, ok := rowMap[sum]
		if !ok {
			rowMap[sum] = []int{i}
		}
		rowMap[sum] = append(vs, i)
	}

	for k := range rowMap {
		slices.SortFunc(rowMap[k], func(a, b int) int {
			return distX[a] - distX[b]
		})
	}

	fmt.Println(rowMap)

	M := len(rowMap) / 2
	targetRow := rowMap[smallestSum+(M*2)]
	return targetRow[len(targetRow)/2]
}

func bfs(g map[int][]int, s int) map[int]int {
	dist := make(map[int]int)
	visited := make(map[int]bool)
	for u := range g {
		dist[u] = 0
		visited[u] = false
	}
	queue := Queue{}
	visited[s] = true
	queue.Add(s)

	for !queue.Empty() {
		u := queue.Pop()
		for _, v := range g[u] {
			if !visited[v] {
				dist[v] = dist[u] + 1
				visited[v] = true
				queue.Add(v)
			}
		}
	}

	return dist
}

func fillGraph(g *map[int][]int) {
	for u, vs := range *g {
		for _, v := range vs {
			vd, ok := (*g)[v]
			if !ok {
				(*g)[v] = []int{u}
			} else if !slices.Contains(vd, u) {
				(*g)[v] = append(vd, u)
			}
		}
	}
}

func readFile(name string) map[int][]int {
	f, err := os.Open(name)

	defer f.Close()

	if err != nil {
		log.Panicln(err)
	}

	scanner := bufio.NewScanner(f)
	graph := make(map[int][]int)

	for scanner.Scan() {
		text := scanner.Text()
		s := strings.Split(text, "-")
		v, us := s[0], strings.Split(s[1], ",")
		vi, err := strconv.Atoi(v)
		if err != nil {
			log.Panicln(err)
		}
		uis := make([]int, len(us))
		for i, u := range us {
			ui, err := strconv.Atoi(u)
			if err != nil {
				log.Panicln(err)
			}
			uis[i] = ui
		}
		graph[vi] = append(graph[vi], uis...)
	}

	return graph
}
