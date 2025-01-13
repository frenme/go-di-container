package main

import (
	"fmt"
	"godi/pkg/godi"
)

type SimpleService struct {
	Name string
}

func NewSimpleService() *SimpleService {
	return &SimpleService{Name: "SimpleService"}
}

func main() {
	container := godi.New()
	
	container.Provide(NewSimpleService)
	
	var service *SimpleService
	err := container.Resolve(&service)
	if err != nil {
		panic(err)
	}
	
	fmt.Printf("Service created: %s\n", service.Name)
}