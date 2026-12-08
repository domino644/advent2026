package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"gonum.org/v1/gonum/mat"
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
	d, r, b := readFile("day07/gold/input.txt")
	target := "X"
	varMap := getVariableMap(d, r, b)
	matA, matBx, matBy := createSystemOfEquations(varMap, d, r, b)
	x, y := solve(matA, matBx, matBy, varMap[target])

	fmt.Printf("%f,%f\n", x, y)
}

func solve(matA *mat.Dense, matBx, matBy *mat.VecDense, target int) (float64, float64) {
	var x, y mat.VecDense
	if err := x.SolveVec(matA, matBx); err != nil {
		log.Panicln(err)
	}
	if err := y.SolveVec(matA, matBy); err != nil {
		log.Panicln(err)
	}

	return x.AtVec(target), y.AtVec(target)
}

func createSystemOfEquations(varMap map[string]int, dir []Direct, rel []Relative, bet []Between) (*mat.Dense, *mat.VecDense, *mat.VecDense) {
	rows := len(dir) + len(rel) + len(bet)
	cols := len(varMap)
	A := []float64{}
	Bx := []float64{}
	By := []float64{}

	for _, d := range dir {
		idx := varMap[d.id]

		eq := make([]float64, cols)
		eq[idx] = 1.0
		A = append(A, eq...)

		Bx = append(Bx, float64(d.x))
		By = append(By, float64(d.y))
	}

	for _, r := range rel {
		idxA := varMap[r.id]
		idxB := varMap[r.relativeId]

		eq := make([]float64, cols)
		eq[idxA] = 1.0
		eq[idxB] = -1.0
		A = append(A, eq...)
		Bx = append(Bx, float64(r.vx))
		By = append(By, float64(r.vy))
	}

	for _, b := range bet {
		idxA := varMap[b.id]
		idxB := varMap[b.relativeA]
		idxC := varMap[b.relativeB]

		eq := make([]float64, cols)
		eq[idxA] = 2.0
		eq[idxB] = -1.0
		eq[idxC] = -1.0
		A = append(A, eq...)
		Bx = append(Bx, float64(0.0))
		By = append(By, float64(0.0))
	}

	matA := mat.NewDense(rows, cols, A)
	matBx := mat.NewVecDense(rows, Bx)

	matBy := mat.NewVecDense(rows, By)

	return matA, matBx, matBy
}

func getVariableMap(dir []Direct, rel []Relative, bet []Between) map[string]int {
	i := 0
	varMap := make(map[string]int)

	for _, d := range dir {
		if _, ok := varMap[d.id]; !ok {
			varMap[d.id] = i
			i++
		}
	}

	for _, r := range rel {
		if _, ok := varMap[r.id]; !ok {
			varMap[r.id] = i
			i++
		}
		if _, ok := varMap[r.relativeId]; !ok {
			varMap[r.relativeId] = i
			i++
		}
	}

	for _, b := range bet {
		if _, ok := varMap[b.id]; !ok {
			varMap[b.id] = i
			i++
		}
		if _, ok := varMap[b.relativeA]; !ok {
			varMap[b.relativeA] = i
			i++
		}
		if _, ok := varMap[b.relativeB]; !ok {
			varMap[b.relativeB] = i
			i++
		}
	}

	return varMap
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
