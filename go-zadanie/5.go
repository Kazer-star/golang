package main

import "fmt"

func main() {
	var x, p, y int
	fmt.Scan(&x, &p, &y)

	x *= 100
	y *= 100
	years := 0

	for x < y {
		x += x * p / 100
		years++
	}

	fmt.Println(years)
}
