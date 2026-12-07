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
	g := readFile("day06/gold/input.txt")
	// targetCoords := map[int][2]int{
	// 	1: [2]int{11, 20},
	// 	2: [2]int{10, 22},
	// 	3: [2]int{12, 20},
	// }
	targetCoords := map[int][2]int{
		1: [2]int{47, 30},
		2: [2]int{29, 59},
		3: [2]int{56, 35},
	}
	fillGraph(&g)
	grid := createGrid(g)
	coords := solve(grid, targetCoords, 2026)
	fmt.Println(coords)
}

func solve(grid [][]int, targetCoords map[int][2]int, targetNode int) [2]int {
	idxsMap := make(map[int][2]int)
	for {
		for node := range targetCoords {
			idxsMap[node] = findIndexes(grid, node)
		}
		if isCorrectOrientation(idxsMap, targetCoords) {
			break
		}
		grid = rotateMatrix(grid)
	}
	vector := []int{targetCoords[1][0] - idxsMap[1][0], targetCoords[1][1] - idxsMap[1][1]}
	targetIndexes := findIndexes(grid, targetNode)

	return [2]int{targetIndexes[0] + vector[0], targetIndexes[1] + vector[1]}
}

func isCorrectOrientation(idxs, targetCoords map[int][2]int) bool {
	if (idxs[1][0]-idxs[2][0] == targetCoords[1][0]-targetCoords[2][0]) && (idxs[1][1]-idxs[2][1] == targetCoords[1][1]-targetCoords[2][1]) && (idxs[1][0]-idxs[3][0] == targetCoords[1][0]-targetCoords[3][0]) && (idxs[1][1]-idxs[3][1] == targetCoords[1][1]-targetCoords[3][1]) && (idxs[2][0]-idxs[3][0] == targetCoords[2][0]-targetCoords[3][0]) && (idxs[2][1]-idxs[3][1] == targetCoords[2][1]-targetCoords[3][1]) {
		return true
	}
	return false
}

func findIndexes(grid [][]int, node int) [2]int {
	for i, row := range grid {
		for j := range row {
			if grid[i][j] == node {
				return [2]int{i, j}
			}
		}
	}
	return [2]int{-1, -1}
}

func rotateMatrix(X [][]int) [][]int {
	n := len(X)
	temp := make([][]int, n)
	for i := range n {
		temp[i] = make([]int, n)
	}
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			temp[n-j-1][i] = X[i][j]
		}
	}
	return temp
}

func createGrid(g map[int][]int) [][]int {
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

	grid := make([][]int, len(rowMap[smallestSum]))

	i = 0
	j := smallestSum
	for {
		if row, ok := rowMap[j]; ok {
			grid[i] = row
			j += 2
			i++
		} else {
			break
		}
	}

	return grid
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

func printMat(mat [][]int) {
	for _, row := range mat {
		fmt.Println(row)
	}
}
