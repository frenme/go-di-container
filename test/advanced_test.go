package test

import (
	"godi/pkg/godi"
	"reflect"
	"testing"
)

type TestInterface interface {
	GetValue() string
}

type TestImplementation struct{}

func (t *TestImplementation) GetValue() string {
	return "implementation"
}

func NewTestImplementation() *TestImplementation {
	return &TestImplementation{}
}

func TestInterfaceBinding(t *testing.T) {
	container := godi.New()
	
	interfaceType := reflect.TypeOf((*TestInterface)(nil)).Elem()
	err := container.ProvideAs(NewTestImplementation, interfaceType)
	if err != nil {
		t.Fatalf("Failed to provide interface: %v", err)
	}

	impl, err := container.ResolveByType(interfaceType)
	if err != nil {
		t.Fatalf("Failed to resolve interface: %v", err)
	}

	if impl.(TestInterface).GetValue() != "implementation" {
		t.Error("Interface resolution failed")
	}
}

type A struct{ B *B }
type B struct{ A *A }

func TestCircularDependencyDetection(t *testing.T) {
	container := godi.New()
	
	container.Provide(func(b *B) *A { return &A{B: b} })
	container.Provide(func(a *A) *B { return &B{A: a} })

	var a *A
	err := container.Resolve(&a)
	if err == nil {
		t.Error("Expected circular dependency error")
	}
}

func TestInvoke(t *testing.T) {
	container := godi.New()
	
	container.Provide(NewTestService)

	var called bool
	err := container.Invoke(func(service *TestService) {
		called = true
		if service.Value != "test" {
			t.Errorf("Expected 'test', got '%s'", service.Value)
		}
	})

	if err != nil {
		t.Fatalf("Failed to invoke: %v", err)
	}

	if !called {
		t.Error("Function was not called")
	}
}