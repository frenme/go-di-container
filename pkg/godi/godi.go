package godi

import (
	"godi/internal/container"
	"reflect"
)

type Container = container.Container
type Lifecycle = container.Lifecycle

const (
	Singleton = container.Singleton
	Transient = container.Transient
)

func New() *Container {
	return container.New()
}

func TypeOf[T any]() reflect.Type {
	var zero T
	return reflect.TypeOf(zero)
}

func TypeOfPtr[T any]() reflect.Type {
	var zero *T
	return reflect.TypeOf(zero).Elem()
}