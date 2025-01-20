package main

import (
	"fmt"
	"godi/pkg/godi"
)

type Counter struct {
	value int
}

func (c *Counter) Increment() {
	c.value++
}

func (c *Counter) Value() int {
	return c.value
}

func NewCounter() *Counter {
	return &Counter{value: 0}
}

type Service struct {
	counter *Counter
}

func NewService(counter *Counter) *Service {
	counter.Increment()
	return &Service{counter: counter}
}

func main() {
	fmt.Println("=== Singleton Example ===")
	container1 := godi.New()
	container1.Provide(NewCounter, godi.Singleton)
	container1.Provide(NewService, godi.Singleton)

	var service1 *Service
	container1.Resolve(&service1)
	fmt.Printf("Service1 counter value: %d\n", service1.counter.Value())

	var service2 *Service
	container1.Resolve(&service2)
	fmt.Printf("Service2 counter value: %d\n", service2.counter.Value())
	fmt.Printf("Same counter instance? %t\n", service1.counter == service2.counter)

	fmt.Println("\n=== Transient Example ===")
	container2 := godi.New()
	container2.Provide(NewCounter, godi.Transient)
	container2.Provide(NewService, godi.Transient)

	var service3 *Service
	container2.Resolve(&service3)
	fmt.Printf("Service3 counter value: %d\n", service3.counter.Value())

	var service4 *Service
	container2.Resolve(&service4)
	fmt.Printf("Service4 counter value: %d\n", service4.counter.Value())
	fmt.Printf("Same counter instance? %t\n", service3.counter == service4.counter)
}