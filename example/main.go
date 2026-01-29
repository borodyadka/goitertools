package main

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/borodyadka/goitertools/xiter"
)

func print[T any](val T) {
	fmt.Printf("%v\n", val)
}

func main() {
	vals := []int{1, 2, 3}

	res := xiter.Pipe4(
		xiter.Map(func(val int) int { return val * 2 }),
		xiter.Filter(func(val int) bool { return val%2 == 0 }),
		xiter.Each[int](print),
		xiter.Fold(func(acc string, val int) string {
			acc += strconv.Itoa(val)
			return acc
		}),
	)(slices.Values(vals))

	print(res)
}
