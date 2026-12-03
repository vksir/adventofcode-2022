package main

import (
	"aoc/util"
	"fmt"
	"strings"
)

var (
	rawData = util.ReadInput("input.txt")
)

func parse() {
	for _, line := range strings.Split(rawData, "\n") {
		fmt.Println(line)
	}
}

func solve1() (result int) {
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
