package main

import (
	"fmt"
)

type IProduct interface {
	GetName() string
	GetWeight() uint64
}

type Product struct {
	name   string
	weight uint64
}

func (product *Product) GetName() string {
	return product.name
}
func (product *Product) GetWeight() uint64 {
	return product.weight
}

type concreteProductA struct {
	Product
	price float64
}

func (product *concreteProductA) GetPrice() float64 {
	return product.price
}

type concreteProductB struct {
	Product
	code string
}

func (product *concreteProductB) GetCode() string {
	return product.code
}

type ProductType int

const ProductA ProductType = 0
const ProductB ProductType = 1

func createProduct(t ProductType, name string, weight uint64) IProduct {
	switch t {
	case ProductA:
		return &concreteProductA{name: name, weight: weight, price: 123.12}
	case ProductB:
		return &concreteProductB{name: name, weight: weight, code: "asd"}
	}

	return nil
}

func main() {
	var products = [...]IProduct{
		createProduct(ProductA, "A1", 14),
		createProduct(ProductB, "B1", 6),
		createProduct(ProductB, "B2", 4),
		createProduct(ProductA, "A2", 8),
		createProduct(ProductB, "B3", 9),
	}

	for _, p := range products {
		fmt.Printf("type=%T, value=%v\n", p, p)
	}
}
