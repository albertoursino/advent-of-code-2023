package main

import (
	"fmt"
	"os"
)

func main() {
	data, _ := os.ReadFile("../inputs/p1.txt")
	fmt.Println("Advent of Code!")
	fmt.Println(string(data))
}
