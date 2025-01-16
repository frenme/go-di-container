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
	
	if c.building[typ] {
		c.mu.RUnlock()
		return reflect.Value{}, fmt.Errorf("circular dependency detected for type %v", typ)
	}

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

	c.mu.Lock()
	c.building[typ] = true
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.building, typ)
		c.mu.Unlock()
	}()

	args, err := c.resolveDependencies(provider.Constructor.Type())
	if err != nil {
		return reflect.Value{}, err
	}

	results := provider.Constructor.Call(args)
	instance := results[0]

	if provider.Lifecycle == Singleton {
		c.mu.Lock()
		c.instances[typ] = instance
		c.mu.Unlock()
	}

	return instance, nil
}

func (c *Container) resolveDependencies(constructorType reflect.Type) ([]reflect.Value, error) {
	numArgs := constructorType.NumIn()
	args := make([]reflect.Value, numArgs)

	for i := 0; i < numArgs; i++ {
		argType := constructorType.In(i)
		arg, err := c.resolve(argType)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve dependency %v: %w", argType, err)
		}
		args[i] = arg
	}

	return args, nil
}