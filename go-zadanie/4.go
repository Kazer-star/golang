package main

import "fmt"

func main() {
	var n, x, sum int
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&x)

		if x >= 10 && x <= 99 && x%8 == 0 {
			sum += x
		}
	}

	fmt.Println(sum)
}
