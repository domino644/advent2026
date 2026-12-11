package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const (
	block  = '#'
	free   = '.'
	robot  = '@'
	safety = 'S'
)

type Queue struct {
	items [][2]int
}

func (s *Queue) Add(a [2]int) {
	s.items = append(s.items, a)
}

func (s *Queue) Pop() [2]int {
	output := s.items[0]

	s.items = s.items[1:]

	return output
}

func (s Queue) Empty() bool {
	return len(s.items) == 0
}

func main() {
	name := "day10/silver/input.txt"

	regions := readFile(name)
	output := 1
	for _, region := range regions {
		output *= calcRegion(region)
	}

	fmt.Println(output)
}

func calcRegion(region [][]rune) int {
	height, width := len(region), len(region[0])

	distances, visited := make([][]int, height), make([][]bool, height)
	for i := range height {
		d := make([]int, width)
		for j := range d {
			d[j] = -1
		}
		v := make([]bool, width)
		distances[i] = d
		visited[i] = v
	}

	robots, safeties := findRobotsAndSafeties(region)
	output := 0

	for i := range robots {
		rx, ry, sx, sy := robots[i][0], robots[i][1], safeties[i][0], safeties[i][1]

		output += bfs(region, &distances, &visited, rx, ry, sx, sy)
	}

	return output
}

func bfs(region [][]rune, distances *[][]int, visited *[][]bool, sx, sy, tx, ty int) int {
	height, width := len(region), len(region[0])
	queue := Queue{}
	queue.Add([2]int{sx, sy})
	(*visited)[sx][sy] = true
	(*distances)[sx][sy] = 0
	moves := [][2]int{
		{1, 0},
		{0, 1},
		{-1, 0},
		{0, -1},
	}

	for !queue.Empty() {
		neigh := queue.Pop()
		nx, ny := neigh[0], neigh[1]
		for _, move := range moves {
			mx, my := nx+move[0], ny+move[1]

			if 0 <= mx && mx < height && 0 <= my && my < width {
				if !(*visited)[mx][my] && region[mx][my] != block {
					(*distances)[mx][my] = (*distances)[nx][ny] + 1
					(*visited)[mx][my] = true
					queue.Add([2]int{mx, my})
				}
			}

		}
	}

	return (*distances)[tx][ty]
}

func findRobotsAndSafeties(region [][]rune) ([][2]int, [][2]int) {
	robots, safeties := [][2]int{}, [][2]int{}
	height, width := len(region), len(region[0])

	i, j := 1, 1

	for j < width {
		ch := region[i][j]

		if ch == robot {
			robots = append(robots, [2]int{i, j})
		}

		j++
	}

	i, j = height-2, 1

	for j < width {
		ch := region[i][j]

		if ch == safety {
			safeties = append(safeties, [2]int{i, j})
		}

		j++
	}

	return robots, safeties
}

func readFile(name string) [][][]rune {
	f, err := os.Open(name)

	if err != nil {
		log.Panicln(err)
	}

	scanner := bufio.NewScanner(f)

	regions := [][][]rune{}
	region := [][]rune{}
	for scanner.Scan() {
		row := []rune(scanner.Text())
		if len(row) == 0 {
			regions = append(regions, region)
			region = [][]rune{}
		} else {
			region = append(region, row)
		}
	}
	regions = append(regions, region)

	if err := scanner.Err(); err != nil {
		log.Panicln(err)
	}

	return regions
}
