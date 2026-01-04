package main

import (
	"fmt"
	"iter"
	"math"

	"github.com/apfohl/pzzlr/advent-of-code-2025/inputs"
	"github.com/apfohl/pzzlr/library/files"
	"github.com/apfohl/pzzlr/library/seq"
	"github.com/apfohl/pzzlr/library/structures"
	"github.com/apfohl/pzzlr/library/task"
)

type Button []int

type Machine struct {
	Lights   []bool
	Buttons  []Button
	Joltages []int
}

type ParsingState int

const (
	Lights ParsingState = iota
	Buttons
	Joltages
	Done
)

func parseLine(line string) Machine {
	machine := Machine{
		Lights:   make([]bool, 0),
		Buttons:  make([]Button, 0),
		Joltages: make([]int, 0),
	}

	state := Lights
	currentButton := make(Button, 0)
	currentNumber := 0
	for i := 0; i < len(line); i++ {
		switch state {
		case Lights:
			if line[i] == '[' {
				continue
			}

			if line[i] == ']' {
				i++
				state = Buttons
				continue
			}

			if line[i] == '.' {
				machine.Lights = append(machine.Lights, false)
				continue
			}

			if line[i] == '#' {
				machine.Lights = append(machine.Lights, true)
				continue
			}

		case Buttons:
			if line[i] == ')' {
				currentButton = append(currentButton, currentNumber)
				currentNumber = 0
				machine.Buttons = append(machine.Buttons, currentButton)
				currentButton = make([]int, 0)
				continue
			}

			if line[i] >= '0' && line[i] <= '9' {
				currentNumber = currentNumber*10 + int(line[i]-'0')
				continue
			}

			if line[i] == ',' {
				currentButton = append(currentButton, currentNumber)
				currentNumber = 0
				continue
			}

			if line[i] == '{' {
				state = Joltages
				continue
			}

		case Joltages:
			if line[i] >= '0' && line[i] <= '9' {
				currentNumber = currentNumber*10 + int(line[i]-'0')
				continue
			}

			if line[i] == ',' {
				machine.Joltages = append(machine.Joltages, currentNumber)
				currentNumber = 0
				continue
			}

			if line[i] == '}' {
				machine.Joltages = append(machine.Joltages, currentNumber)
				currentNumber = 0
				state = Done
			}

		default:
			fmt.Printf("Unknown state: %d", state)
		}
	}

	return machine
}

func readMachines() iter.Seq2[int, Machine] {
	return seq.Map(
		files.Lines(inputs.Inputs, "day10.txt"),
		func(index int, line string) (int, Machine) {
			return index, parseLine(line)
		},
	)
}

func switchLights(lights []bool, button Button) {
	for _, i := range button {
		lights[i] = !lights[i]
	}
}

func lightsAreEqual(lhs, rhs []bool) bool {
	if len(lhs) != len(rhs) {
		return false
	}

	for i := range lhs {
		if lhs[i] != rhs[i] {
			return false
		}
	}

	return true
}

type LightsNode struct {
	lights []bool
	depth  int
}

func lightsToKey(lights []bool) string {
	key := make([]byte, len(lights))

	for i, light := range lights {
		if light {
			key[i] = '1'
		} else {
			key[i] = '0'
		}
	}

	return string(key)
}

func simulateLights(machine Machine) int {
	visited := make(map[string]bool)
	queue := structures.NewQueue[LightsNode]()

	root := LightsNode{
		depth:  0,
		lights: make([]bool, len(machine.Lights)),
	}

	visited[lightsToKey(root.lights)] = true
	queue.Push(root)

	for queue.Length() > 0 {
		node := queue.Pop()

		for i := range machine.Buttons {
			lights := make([]bool, len(node.lights))
			copy(lights, node.lights)

			switchLights(lights, machine.Buttons[i])

			key := lightsToKey(lights)
			if visited[key] {
				continue
			}
			visited[key] = true

			if lightsAreEqual(lights, machine.Lights) {
				return node.depth + 1
			}

			queue.Push(LightsNode{
				depth:  node.depth + 1,
				lights: lights,
			})
		}
	}

	return -1
}

func solvePart1() string {
	sum := 0

	for _, machine := range readMachines() {
		sum += simulateLights(machine)
	}

	return fmt.Sprintf("%d", sum)
}

type Matrix struct {
	data         [][]float64
	rows         int
	cols         int
	dependents   []int
	independents []int
}

func NewMatrix(machine Machine) *Matrix {
	rows := len(machine.Joltages)
	cols := len(machine.Buttons)

	data := make([][]float64, rows)
	for i := range data {
		data[i] = make([]float64, cols+1)
	}

	for i, button := range machine.Buttons {
		for _, b := range button {
			data[b][i] = 1
		}
	}

	for i, joltage := range machine.Joltages {
		data[i][cols] = float64(joltage)
	}

	return &Matrix{
		data:         data,
		rows:         rows,
		cols:         cols,
		dependents:   make([]int, 0),
		independents: make([]int, 0),
	}
}

func (m *Matrix) GaussianEliminate() {
	const eps = 1e-9

	rows := m.rows
	cols := m.cols

	pivotRow := 0
	pivotCols := make([]int, 0, min(rows, cols))

	for col := 0; col < cols && pivotRow < rows; col++ {
		maxRow := pivotRow
		maxVal := math.Abs(m.data[pivotRow][col])

		for r := pivotRow + 1; r < rows; r++ {
			if v := math.Abs(m.data[r][col]); v > maxVal {
				maxVal = v
				maxRow = r
			}
		}

		if maxVal < eps {
			continue
		}

		if maxRow != pivotRow {
			m.data[pivotRow], m.data[maxRow] = m.data[maxRow], m.data[pivotRow]
		}

		pivotVal := m.data[pivotRow][col]
		for c := col; c <= cols; c++ {
			m.data[pivotRow][c] /= pivotVal
		}

		for r := pivotRow + 1; r < rows; r++ {
			factor := m.data[r][col]
			if math.Abs(factor) < eps {
				continue
			}

			for c := col; c <= cols; c++ {
				m.data[r][c] -= factor * m.data[pivotRow][c]
			}
		}

		pivotCols = append(pivotCols, col)
		pivotRow++
	}

	for i := len(pivotCols) - 1; i >= 0; i-- {
		row := i
		col := pivotCols[i]

		for r := 0; r < row; r++ {
			factor := m.data[r][col]
			if math.Abs(factor) < eps {
				continue
			}

			for c := col; c <= cols; c++ {
				m.data[r][c] -= factor * m.data[row][c]
			}
		}
	}

	m.dependents = make([]int, 0, len(pivotCols))
	m.independents = make([]int, 0, cols-len(pivotCols))

	isPivot := make([]bool, cols)
	for _, col := range pivotCols {
		isPivot[col] = true
		m.dependents = append(m.dependents, col)
	}

	for c := 0; c < cols; c++ {
		if !isPivot[c] {
			m.independents = append(m.independents, c)
		}
	}
}

func (m *Matrix) Print() {
	for i := 0; i < m.rows; i++ {
		row := ""
		for j := 0; j < m.cols+1; j++ {
			if j > 0 {
				row += " "
			}
			row += fmt.Sprintf("%.0f", m.data[i][j])
		}
		// log.Printf("%s", row)
	}
}

// Solution MinButtonPresses finds a non-negative integer solution x to A x = b
// that minimizes sum(x[i]). It assumes m is already in RREF and that
// m.dependents / m.independents are populated by GaussianEliminate.
type Solution struct {
	Presses []int
	Sum     int
	Found   bool
}

func (m *Matrix) MinButtonPresses(maxFree int) Solution {
	cols := m.cols
	free := m.independents
	pivots := m.dependents

	best := Solution{Found: false}

	// x will hold the current candidate solution (as float64 to align with m.data).
	x := make([]float64, cols)

	var dfs func(idx int)
	dfs = func(idx int) {
		if idx == len(free) {
			// All free vars chosen; compute pivot vars.
			for _, p := range pivots {
				row := findPivotRow(m, p)
				if row == -1 {
					// Shouldn't happen in valid RREF, but be defensive.
					return
				}

				// Equation: x_p + sum_{c>p} a_rc * x_c = b_r
				val := m.data[row][cols] // RHS
				for c := p + 1; c < cols; c++ {
					val -= m.data[row][c] * x[c]
				}

				// Non-negative and integer check.
				if val < -1e-9 {
					return
				}
				ival := math.Round(val)
				if math.Abs(ival-val) > 1e-6 {
					// Not an integer solution -> reject.
					return
				}
				x[p] = ival
			}

			// Now check all vars are non-negative and compute total presses.
			sum := 0
			for c := 0; c < cols; c++ {
				if x[c] < -1e-9 {
					return
				}
				sum += int(math.Round(x[c]))
			}

			if !best.Found || sum < best.Sum {
				best.Found = true
				best.Sum = sum
				best.Presses = make([]int, cols)
				for c := 0; c < cols; c++ {
					best.Presses[c] = int(math.Round(x[c]))
				}
			}

			return
		}

		// Recurse: try all allowed integer values for this free variable.
		col := free[idx]
		for v := 0; v <= maxFree; v++ {
			x[col] = float64(v)
			dfs(idx + 1)
		}
	}

	dfs(0)
	return best
}

func findPivotRow(m *Matrix, pivotCol int) int {
	for r := 0; r < m.rows; r++ {
		// In RREF the pivot will be exactly 1 in its row and 0 elsewhere.
		if math.Abs(m.data[r][pivotCol]-1.0) < 1e-9 {
			return r
		}
	}
	return -1
}

func solvePart2() string {
	sum := 0

	for _, machine := range readMachines() {
		matrix := NewMatrix(machine)
		matrix.GaussianEliminate()
		sol := matrix.MinButtonPresses(1000)

		sum += sol.Sum
	}

	return fmt.Sprintf("%d", sum)
}

func main() {
	fmt.Print(task.Run(task.Parts{
		solvePart1,
		solvePart2,
	}))
}
