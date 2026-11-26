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

type IItem interface {
	GetCount() uint64
}

type Item struct {
	count uint64
}

func (item *Item) GetCount() uint64 {
	return item.count
}

type IFactory interface {
	CreateProduct(name string, weight uint64) IProduct
	CreateItem(count uint64) IItem
}

type concreteProductA struct {
	Product
	price float64
}

func (product *concreteProductA) GetPrice() float64 {
	return product.price
}

type concreteItemA struct {
	Item
}

type concreteProductB struct {
	Product
	code string
}

func (product *concreteProductB) GetCode() string {
	return product.code
}

type concreteItemB struct {
	Item
}

type concreteFactoryA struct {
	price float64
}

func (factory *concreteFactoryA) CreateProduct(name string, weight uint64) IProduct {
	var product = concreteProductA{name: name, weight: weight, price: factory.price}
	return &product
}
func (factory *concreteFactoryA) CreateItem(count uint64) IItem {
	var item = concreteItemA{count: count}
	return &item
}

type concreteFactoryB struct {
	code string
}

func (factory *concreteFactoryB) CreateProduct(name string, weight uint64) IProduct {
	var product = concreteProductB{name: name, weight: weight, code: factory.code}
	return &product
}
func (factory *concreteFactoryB) CreateItem(count uint64) IItem {
	var item = concreteItemB{count: count}
	return &item
}

type FactoryType int

const FactoryA FactoryType = 0
const FactoryB FactoryType = 1

func getFactory(t FactoryType) IFactory {
	switch t {
	case FactoryA:
		return &concreteFactoryA{price: 323.76}
	case FactoryB:
		return &concreteFactoryB{code: "fm29ui34"}
	}

	return nil
}

func main() {
	var factoryA = getFactory(FactoryA)
	var factoryB = getFactory(FactoryB)

	var products = [...]IProduct{
		factoryA.CreateProduct("A1", 14),
		factoryB.CreateProduct("B1", 6),
		factoryB.CreateProduct("B2", 4),
		factoryA.CreateProduct("A2", 8),
		factoryB.CreateProduct("B3", 9),
	}

	var items = [...]IItem{
		factoryA.CreateItem(0),
		factoryA.CreateItem(1),
		factoryA.CreateItem(2),
		factoryA.CreateItem(3),
		factoryA.CreateItem(4),
	}

	for _, p := range products {
		fmt.Printf("type=%T, value=%v\n", p, p)
	}

	for _, i := range items {
		fmt.Printf("type=%T, value=%v\n", i, i)
	}
}
