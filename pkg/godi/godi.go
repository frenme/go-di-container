package godi

import (
	"godi/internal/container"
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