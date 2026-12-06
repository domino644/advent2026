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
	g := readFile("day06/silver/input.txt")
	mat := createAdjencyMatrix(g)
	center := solve(mat)

	fmt.Println(center)
}

func solve(g [][]int) int {
	N := len(g)
	corners := make([]int, 4)
	i := 0
	for u, neighbours := range g {
		sum := 0
		for _, n := range neighbours {
			sum += n
		}
		if sum == 2 {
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

	coords := make([][]int, N)
	for i := range coords {
		coords[i] = []int{distX[i], distY[i]}
	}

	rowMap := make(map[int][]int)

	smallestSum := math.MaxInt

	for i, co := range coords {
		sum := co[0] + co[1]
		fmt.Printf("sum=%d+%d=%d\n", sum, co[0], co[1])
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

	firstRow := rowMap[smallestSum]
	a := len(firstRow)
	r := a / 2
	middleRow := rowMap[smallestSum+r*2]

	return middleRow[r] + 1
}

func bfs(g [][]int, s int) []int {
	dist := make([]int, len(g))
	visited := make([]bool, len(g))
	queue := Queue{}
	dist[s] = 0
	visited[s] = true
	queue.Add(s)

	for !queue.Empty() {
		u := queue.Pop()
		for v := range g[u] {
			if !visited[v] && g[u][v] == 1 {
				dist[v] = dist[u] + 1
				visited[v] = true
				queue.Add(v)
			}
		}
	}

	return dist
}

func createAdjencyMatrix(g map[int][]int) [][]int {
	seen := make(map[int]bool)
	for u, vs := range g {
		if _, ok := seen[u]; !ok {
			seen[u] = true
		}
		for _, v := range vs {
			if _, ok := seen[v]; !ok {
				seen[v] = true
			}
		}
	}
	N := len(seen)

	matrix := make([][]int, N)
	for i := range N {
		row := make([]int, N)
		matrix[i] = row
	}

	for u, vs := range g {
		for _, v := range vs {
			matrix[u-1][v-1] = 1
			matrix[v-1][u-1] = 1
		}
	}

	return matrix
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

func printMat[T any](m [][]T) {
	for i, row := range m {
		fmt.Printf("%d: ", i)
		fmt.Println(row)
	}
}
