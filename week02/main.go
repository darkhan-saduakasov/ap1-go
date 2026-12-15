package main

import (
	"catalogapp/catalog"
	"fmt"
)

func main() {
	b := catalog.Book{
		ID:     1,
		Title:  "Learning Go",
		Author: "Jon Bodner",
		Year:   2024,
	}

	fmt.Println(b)
}
