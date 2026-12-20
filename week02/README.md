# Week 2: Book Catalog

The catalog keeps books in a slice so it can list them in the order they were added. A map connects each book ID to its position in that slice, which makes finding a book by ID quick. The map stores positions instead of book copies, so changing a title only changes the book in one place. When a book is removed, the positions of later books in the map are updated.
