package main

import "fmt"

func main() {
	fmt.Println(Persistence(39))
}

func Persistence(n int) int {
	count := 0
	for n >= 10 {
		product := 1
		for m := n; m > 0; m /= 10 {
			product *= m % 10
		}
		n = product
		count++
	}
	return count
}
