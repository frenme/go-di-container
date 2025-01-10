package container

import (
	"fmt"
	"reflect"
)

func (c *Container) Provide(constructor interface{}, lifecycle ...Lifecycle) error {
	constructorValue := reflect.ValueOf(constructor)
	constructorType := constructorValue.Type()

	if constructorType.Kind() != reflect.Func {
		return fmt.Errorf("constructor must be a function")
	}

	if constructorType.NumOut() != 1 {
		return fmt.Errorf("constructor must return exactly one value")
	}

	returnType := constructorType.Out(0)

	lc := Singleton
	if len(lifecycle) > 0 {
		lc = lifecycle[0]
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.providers[returnType] = &Provider{
		Constructor: constructorValue,
		Lifecycle:   lc,
	}

	return nil
}