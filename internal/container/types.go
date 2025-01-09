package container

import (
	"reflect"
	"sync"
)

type Lifecycle int

const (
	Singleton Lifecycle = iota
	Transient
)

type Provider struct {
	Constructor reflect.Value
	Lifecycle   Lifecycle
}

type Container struct {
	mu           sync.RWMutex
	providers    map[reflect.Type]*Provider
	instances    map[reflect.Type]reflect.Value
	building     map[reflect.Type]bool
}

func New() *Container {
	return &Container{
		providers: make(map[reflect.Type]*Provider),
		instances: make(map[reflect.Type]reflect.Value),
		building:  make(map[reflect.Type]bool),
	}
}