package main

import "fmt"

func sub(x, y int) int {
	return x - y
}

func main() {
	fmt.Println("hello world")
	var x, y int = inc(2)
	fmt.Println(x, y)
}

func inc(x int) (int, int) {
	return x + 1, x - 1
}
