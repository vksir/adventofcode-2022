package main

import (
	"aoc/util"
	"fmt"
	"slices"
	"strings"
)

var (
	rawData   = util.ReadInput("input.txt")
	rows      [][]byte
	rowValues [][]int
)

func parse() {
	for _, line := range strings.Split(rawData, "\n") {
		lineSplit := strings.Split(line, " ")
		rows = append(rows, []byte(lineSplit[0]))

		valueSplit := strings.Split(lineSplit[1], ",")
		var rowValue []int
		for _, s := range valueSplit {
			rowValue = append(rowValue, util.MustAtoi(s))
		}
		rowValues = append(rowValues, rowValue)
	}
}

func count(row []byte, rowValue []int) int {
	//msg := fmt.Sprintf("count(%v, %v)", string(row), rowValue)
	result := func() int {
		rowValueCopy := rowValue[:]
		if len(rowValueCopy) == 0 {
			if slices.Contains(row, '#') {
				return 0
			} else {
				return 1
			}
		}

		springsCnt := 0
		for i := 0; i < len(row); i++ {
			switch row[i] {
			case '.':
				if springsCnt > 0 {
					if len(rowValueCopy) > 0 && springsCnt == rowValueCopy[0] {
						rowValueCopy = rowValueCopy[1:]
					} else {
						return 0
					}
					springsCnt = 0
				}
			case '#':
				springsCnt++
			case '?':
				if springsCnt > 0 {
					if len(rowValueCopy) > 0 && springsCnt < rowValueCopy[0] {
						rowCopy := slices.Clone(row)
						rowCopy[i] = '#'
						return count(rowCopy, rowValue)
					} else if len(rowValueCopy) > 0 && springsCnt == rowValueCopy[0] {
						rowCopy := slices.Clone(row)
						rowCopy[i] = '.'
						return count(rowCopy, rowValue)
					} else {
						return 0
					}
				} else {
					rowCopy := slices.Clone(row)
					rowCopy[i] = '.'
					a := count(rowCopy, rowValue)
					rowCopy = slices.Clone(row)
					rowCopy[i] = '#'
					b := count(rowCopy, rowValue)
					return a + b
				}
			}
		}

		if springsCnt > 0 {
			if len(rowValueCopy) > 0 && springsCnt == rowValueCopy[0] {
				rowValueCopy = rowValueCopy[1:]
				springsCnt = 0
			}
		}

		if springsCnt > 0 || len(rowValueCopy) > 0 {
			return 0
		} else {
			return 1
		}
	}()
	//fmt.Printf("%v = %v\n", msg, result)
	return result
}

func solve1() (result int) {
	for i := 0; i < len(rows); i++ {
		c := count(rows[i], rowValues[i])
		result += c
		fmt.Println(string(rows[i]), c)
	}
	return
}

func solve2() (result int) {
	return
}

func main() {
	parse()
	util.TimeIt(func() {
		fmt.Println("Part1:", solve1())
		fmt.Println("Part2:", solve2())
	})
}
