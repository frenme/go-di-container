package test

import (
	"godi/pkg/godi"
	"testing"
)

type TestService struct {
	Value string
}

func NewTestService() *TestService {
	return &TestService{Value: "test"}
}

type TestDependency struct {
	Service *TestService
}

func NewTestDependency(service *TestService) *TestDependency {
	return &TestDependency{Service: service}
}

func TestProvideAndResolve(t *testing.T) {
	container := godi.New()
	
	err := container.Provide(NewTestService)
	if err != nil {
		t.Fatalf("Failed to provide service: %v", err)
	}

	var service *TestService
	err = container.Resolve(&service)
	if err != nil {
		t.Fatalf("Failed to resolve service: %v", err)
	}

	if service.Value != "test" {
		t.Errorf("Expected 'test', got '%s'", service.Value)
	}
}

func TestDependencyInjection(t *testing.T) {
	container := godi.New()
	
	container.Provide(NewTestService)
	container.Provide(NewTestDependency)

	var dependency *TestDependency
	err := container.Resolve(&dependency)
	if err != nil {
		t.Fatalf("Failed to resolve dependency: %v", err)
	}

	if dependency.Service.Value != "test" {
		t.Errorf("Expected 'test', got '%s'", dependency.Service.Value)
	}
}