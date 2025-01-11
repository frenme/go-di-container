package container

import (
	"fmt"
	"reflect"
)

func (c *Container) Resolve(target interface{}) error {
	targetValue := reflect.ValueOf(target)
	if targetValue.Kind() != reflect.Ptr {
		return fmt.Errorf("target must be a pointer")
	}

	targetType := targetValue.Elem().Type()
	resolved, err := c.resolve(targetType)
	if err != nil {
		return err
	}

	targetValue.Elem().Set(resolved)
	return nil
}

func (c *Container) resolve(typ reflect.Type) (reflect.Value, error) {
	c.mu.RLock()
	
	if instance, exists := c.instances[typ]; exists {
		c.mu.RUnlock()
		return instance, nil
	}

	provider, exists := c.providers[typ]
	if !exists {
		c.mu.RUnlock()
		return reflect.Value{}, fmt.Errorf("no provider found for type %v", typ)
	}
	c.mu.RUnlock()

	results := provider.Constructor.Call([]reflect.Value{})
	instance := results[0]

	if provider.Lifecycle == Singleton {
		c.mu.Lock()
		c.instances[typ] = instance
		c.mu.Unlock()
	}

	return instance, nil
}