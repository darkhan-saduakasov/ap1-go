package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func main() {
	c := catalog.New()
	if err := c.Add(catalog.Book{ID: 1, Title: "Old Title"}); err != nil {
		fmt.Println(err)
		return
	}
	if err := c.Rename(1, "New Title"); err != nil {
		fmt.Println(err)
		return
	}
	b, err := c.FindByID(1)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(b.Title)
	fmt.Println(errors.Is(c.Rename(42, "Missing"), catalog.ErrNotFound))
}
