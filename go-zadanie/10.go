package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	a := n/100000 + n/10000%10 + n/1000%10
	b := n/100%10 + n/10%10 + n%10

	if a == b {
		fmt.Println("YES")
	} else {
		fmt.Println("NO")
	}
}
