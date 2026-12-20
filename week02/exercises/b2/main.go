package main

import "fmt"

func main() {
	// Prediction: 2 3 3 3 4 6.
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))
}
