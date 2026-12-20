package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

func main() {
	c := catalog.New()
	for _, b := range []catalog.Book{
		{ID: 1, Title: "First"},
		{ID: 2, Title: "Middle"},
		{ID: 3, Title: "Third"},
	} {
		if err := c.Add(b); err != nil {
			fmt.Println(err)
			return
		}
	}
	if err := c.Remove(2); err != nil {
		fmt.Println(err)
		return
	}
	b, err := c.FindByID(3)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Found after removal:", b.Title)
	fmt.Println("Remaining books:", c.Len())
	fmt.Println(errors.Is(c.Remove(2), catalog.ErrNotFound))
}
