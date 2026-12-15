package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, _ := os.ReadFile("../inputs/p1.txt")
	// fmt.Println("Advent of Code!")
	// fmt.Println(string(data))

	str_data := string(data)

	var result int
	for _, b := range strings.Split(str_data, "\n") {
		// fmt.Printf("string %d: %s\n", i, b)
		l := 0
		r := len(b) - 1
		var ln, rn int
		for l < len(b) {
			n, err := strconv.Atoi(string(b[l]))
			if err == nil {
				ln = n
				break
			}
			l++
		}
		for r >= l {
			n, err := strconv.Atoi(string(b[r]))
			if err == nil {
				rn = n
				break
			}
			r--
		}
		value := strconv.Itoa(ln) + strconv.Itoa(rn)
		// fmt.Println(value)
		final_v, _ := strconv.Atoi(value)
		fmt.Printf("%s: %d\n", b, final_v)
		result += final_v
	}

	fmt.Println(result)
}
