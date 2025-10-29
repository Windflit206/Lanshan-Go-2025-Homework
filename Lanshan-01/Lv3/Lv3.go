package main

import "fmt"

func fac(n int) int {
	var m int = 1
	var multi int = 1
	for m = 1; m-1 < n; m++ {
		multi *= m
	}
	return multi
}

func main() {
	var n int
	fmt.Println("输入整数n")
	fmt.Scan(&n)
	result := fac(n)
	fmt.Println("n的阶乘为", result)
}
