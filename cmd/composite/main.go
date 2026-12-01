package main

import "fmt"

type Searchable interface {
	Search(string) bool
}

type File struct {
	name string
}

func (f File) GetName() string {
	return f.name
}

func (f File) Search(keyword string) bool {
	fmt.Printf("Searching for keyword=%s in file %s\n", keyword, f.name)
	return false
}

type Directory struct {
	searchables []Searchable
	name        string
}

func (d Directory) GetName() string {
	return d.name
}

func (d Directory) Search(keyword string) bool {
	fmt.Printf("Searching for keyword=%s in directory %s\n", keyword, d.name)
	for _, s := range d.searchables {
		if s.Search(keyword) {
			return true
		}
	}
	return false
}

func main() {
	file1 := File{name: "File1.txt"}
	file2 := File{name: "File2.txt"}
	file3 := File{name: "File3.txt"}

	dir1 := Directory{name: "Dir1", searchables: []Searchable{file2, file3}}
	dir2 := Directory{name: "Dir2", searchables: []Searchable{dir1}}
	dir3 := Directory{name: "Dir3", searchables: []Searchable{dir2, file1}}

	dir3.Search("qwerty")
}
