package main

import "fmt"

func calc(nums []int, op string, ch chan int) {
	if op == "max" {
		m := nums[0]
		for _, v := range nums {
			if v > m {
				m = v
			}
		}
		ch <- m
	} else if op == "prod" {
		p := 1
		for _, v := range nums {
			p *= v
		}
		ch <- p
	} else if op == "pares" {
		c := 0
		for _, v := range nums {
			if v%2 == 0 {
				c++
			}
		}
		ch <- c
	}
}

func main() {
	nums := []int{4, 7, 2, 9, 6}
	ch := make(chan int)

	go calc(nums, "max", ch)
	go calc(nums, "prod", ch)
	go calc(nums, "pares", ch)

	fmt.Println("Máximo:", <-ch)
	fmt.Println("Producto:", <-ch)
	fmt.Println("Pares:", <-ch)
}