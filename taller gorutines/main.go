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

