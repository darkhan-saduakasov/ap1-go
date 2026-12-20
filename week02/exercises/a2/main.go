package main

import (
	"fmt"

	"catalogapp/catalog"
)

func main() {
	c := catalog.New()
	books := []catalog.Book{
		{ID: 1, Title: "Learning Go"},
		{ID: 2, Title: "Python Basics"},
		{ID: 3, Title: "Let's GO"},
	}
	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println(err)
			return
		}
	}
	for _, b := range c.Search("go") {
		fmt.Println(b.Title)
	}
}
