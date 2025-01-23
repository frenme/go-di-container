A dependency injection container for Go in under six hundred lines. Register constructors with Provide, ask for a value with Resolve, and the container works out the order. It supports singletons and binding a constructor to an interface with ProvideAs.

Three demos you can run: basic, interfaces and lifecycle.

    go run ./demos/basic
    go test ./...
