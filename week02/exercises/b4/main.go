package main

import (
	"fmt"

	"catalogapp/catalog"
)

func main() {
	books := []catalog.Book{
		{ID: 1, Title: "Let's Go", Year: 2022},
		{ID: 2, Title: "Learning Go", Year: 2024},
		{ID: 3, Title: "Another Book", Year: 2022},
	}
	byYear := make(map[int]int)
	for _, b := range books {
		byYear[b.Year]++
	}
	fmt.Println("Books from 2022:", byYear[2022])
}
