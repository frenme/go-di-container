package test

import (
	"godi/pkg/godi"
	"testing"
)

func TestSingletonLifecycle(t *testing.T) {
	container := godi.New()
	
	container.Provide(NewTestService, godi.Singleton)

	var service1 *TestService
	var service2 *TestService
	
	container.Resolve(&service1)
	container.Resolve(&service2)

	if service1 != service2 {
		t.Error("Singleton services should be the same instance")
	}
}

func TestTransientLifecycle(t *testing.T) {
	container := godi.New()
	
	container.Provide(NewTestService, godi.Transient)

	var service1 *TestService
	var service2 *TestService
	
	container.Resolve(&service1)
	container.Resolve(&service2)

	if service1 == service2 {
		t.Error("Transient services should be different instances")
	}
}