package util

import (
	"fmt"
	"os"
	"path"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func ReadInput(filename string) string {
	c, err := os.ReadFile(getInputPath(filename))
	if err != nil {
		panic(err)
	}
	return strings.ReplaceAll(string(c), "\r\n", "\n")
}

func getInputPath(filename string) string {
	_, p, _, _ := runtime.Caller(2)
	return path.Join(path.Dir(p), filename)
}

func TimeIt(f func()) {
	t := time.Now()
	f()
	fmt.Printf("Cost: %.3fms\n", float64(time.Since(t).Microseconds()/1e3))
}

func MustAtoi(s string) int {
	num, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return num
}

func Assert(b bool) {
	if !b {
		panic("Assert failed")
	}
}
