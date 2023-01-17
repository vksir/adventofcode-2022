package main

import (
	"aoc/util"
	"fmt"
	"strings"
)

const (
	acc = "acc"
	jmp = "jmp"
	nop = "nop"
)

type Instruction struct {
	op  string
	val int
}

type Data struct {
	instructions []Instruction
}

func NewData(filename string) *Data {
	d := Data{}
	d.parse(util.ReadInput(filename))
	return &d
}

func (d *Data) parse(content string) {
	for _, line := range strings.Split(content, "\n") {
		res := strings.Split(line, " ")
		d.instructions = append(d.instructions, Instruction{
			op:  res[0],
			val: util.MustAtoi(res[1]),
		})
	}
}

type Solve1 struct {
	data *Data
}

func NewSolve1(d *Data) *Solve1 {
	return &Solve1{d}
}

func (s *Solve1) Run() int {
	result, finished := execute(s.data.instructions)
	if finished {
		panic("Beyond expectation")
	}
	return result
}

type Solve2 struct {
	data *Data
}

func NewSolve2(d *Data) *Solve2 {
	return &Solve2{d}
}

func (s *Solve2) Run() int {
	for i := range s.data.instructions {
		switch s.data.instructions[i].op {
		case jmp:
			s.data.instructions[i].op = nop
			result, finished := execute(s.data.instructions)
			if finished {
				return result
			}
			s.data.instructions[i].op = jmp
		case nop:
			s.data.instructions[i].op = jmp
			result, finished := execute(s.data.instructions)
			if finished {
				return result
			}
			s.data.instructions[i].op = nop
		}
	}
	panic("Beyond expectation")
}

func execute(instructions []Instruction) (result int, finished bool) {
	visited := make([]bool, len(instructions))
	i := 0
	for i >= 0 && i < len(instructions) {
		if visited[i] {
			return result, false
		}
		visited[i] = true
		switch instructions[i].op {
		case acc:
			result += instructions[i].val
			i++
		case jmp:
			i += instructions[i].val
		case nop:
			i++
		default:
			panic("Beyond expectation")
		}
	}
	if i < 0 {
		panic("Beyond expectation")
	}
	return result, true
}

func main() {
	data := NewData("input.txt")
	util.TimeIt(func() {
		fmt.Println("Part1:", NewSolve1(data).Run())
		fmt.Println("Part2:", NewSolve2(data).Run())
	})
}
