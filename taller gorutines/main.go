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
