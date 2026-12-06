package main

import "fmt"

type Iterator interface {
	HasNext() bool
	Next() (Book, bool)
}

type Book struct {
	Title string
}

type BookShelf struct {
	books []Book
}

func (s *BookShelf) AddBook(book Book) {
	s.books = append(s.books, book)
}

func (s *BookShelf) CreateIterator() Iterator {
	return &BookIterator{
		books: s.books,
		index: 0,
	}
}

type BookIterator struct {
	books []Book
	index int
}

func (i *BookIterator) HasNext() bool {
	return i.index < len(i.books)
}

func (i *BookIterator) Next() (Book, bool) {
	if !i.HasNext() {
		return Book{}, false
	}

	book := i.books[i.index]
	i.index++

	return book, true
}

func main() {
	shelf := &BookShelf{}

	shelf.AddBook(Book{Title: "The Hobbit"})
	shelf.AddBook(Book{Title: "Dune"})
	shelf.AddBook(Book{Title: "1984"})

	iterator := shelf.CreateIterator()

	for iterator.HasNext() {
		book, _ := iterator.Next()
		fmt.Println(book.Title)
	}
}
