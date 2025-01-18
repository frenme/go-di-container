package container

import (
	"fmt"
	"reflect"
)

func (c *Container) Invoke(fn interface{}) error {
	fnValue := reflect.ValueOf(fn)
	fnType := fnValue.Type()

	if fnType.Kind() != reflect.Func {
		return fmt.Errorf("argument must be a function")
	}

	args, err := c.resolveDependencies(fnType)
	if err != nil {
		return err
	}

	fnValue.Call(args)
	return nil
}

func (c *Container) ResolveByType(typ reflect.Type) (interface{}, error) {
	resolved, err := c.resolve(typ)
	if err != nil {
		return nil, err
	}
	return resolved.Interface(), nil
}