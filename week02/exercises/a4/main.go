package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

type SliceCatalog struct {
	books []catalog.Book
}

func (c *SliceCatalog) FindByID(id int) (catalog.Book, error) {
	for _, b := range c.books {
		if b.ID == id {
			return b, nil
		}
	}
	return catalog.Book{}, fmt.Errorf("find %d: %w", id, catalog.ErrNotFound)
}

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)
	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found:", b)
}

func main() {
	book := catalog.Book{ID: 1, Title: "Learning Go", Author: "Jon Bodner", Year: 2024}
	regular := catalog.New()
	if err := regular.Add(book); err != nil {
		fmt.Println(err)
		return
	}
	slice := &SliceCatalog{books: []catalog.Book{book}}
	show(regular, 1)
	show(slice, 1)
	show(slice, 42)
	fmt.Println("For 100,000 books, Catalog finds an ID faster because it uses a map.")
	fmt.Println("SliceCatalog checks books one by one, so its search can take much longer.")
}
