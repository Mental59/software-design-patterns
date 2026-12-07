package main

import "fmt"

type EvictionAlgo interface {
	evict(c *Cache)
}

type FIFO struct{}

func (f *FIFO) evict(c *Cache) {
	fmt.Printf("Evicting cache %+v by FIFO strategy\n", *c)
}

type LRU struct{}

func (f *LRU) evict(c *Cache) {
	fmt.Printf("Evicting cache %+v by LRU strategy\n", *c)
}

type LFU struct{}

func (f *LFU) evict(c *Cache) {
	fmt.Printf("Evicting cache %+v by LFU strategy\n", *c)
}

type Cache struct {
	capacity     uint
	maxCapacity  uint
	evictionAlgo EvictionAlgo
}

func (c *Cache) Add(key string, value any) {
	if c.capacity == c.maxCapacity {
		c.evictionAlgo.evict(c)
		c.capacity--
	}

	c.capacity++
	fmt.Printf("Added key=%s with value=%v\n", key, value)
}

func (c *Cache) SetEvictionAlgo(algo EvictionAlgo) {
	c.evictionAlgo = algo
}

func main() {
	fifo := FIFO{}
	lru := LRU{}
	lfu := LFU{}

	cache := Cache{
		capacity:     0,
		maxCapacity:  2,
		evictionAlgo: &fifo,
	}

	cache.Add("a", 1)
	cache.Add("b", 2)
	cache.Add("c", 3)

	cache.SetEvictionAlgo(&lru)

	cache.Add("e", 4)

	cache.SetEvictionAlgo(&lfu)

	cache.Add("f", 5)
}
