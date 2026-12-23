package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

func algorithm() {
	data, _ := os.ReadFile("p6.txt")
	str_data := string(data)

	rows := strings.Split(str_data, "\n")
	time := strings.Split(strings.ReplaceAll(strings.ReplaceAll(rows[0], "\r", ""), " ", ""), ":")[1]
	distance := strings.ReplaceAll(strings.Split(rows[1], ":")[1], " ", "")

	t, _ := strconv.Atoi(time)
	dg, _ := strconv.Atoi(distance)
	delta := float64(t*t - 4*dg)
	x1 := (float64(t) + math.Sqrt(delta)) / 2
	x2 := (float64(t) - math.Sqrt(delta)) / 2

	if x1-math.Floor(x1) == 0 {
		x1 = math.Floor(x1) - 1
	} else {
		x1 = math.Floor(x1)
	}

	sols := x1 - math.Floor(x2)

	fmt.Printf("%.0f\n", sols)
}

func main() {
	start := time.Now()
	algorithm()
	fmt.Println(time.Since(start))
}
