package main

import (
	"fmt"
	"godi/pkg/godi"
	"reflect"
)

type Logger interface {
	Log(message string)
}

type FileLogger struct {
	filename string
}

func (f *FileLogger) Log(message string) {
	fmt.Printf("[FILE] %s: %s\n", f.filename, message)
}

type Service struct {
	logger Logger
}

func NewFileLogger() *FileLogger {
	return &FileLogger{filename: "app.log"}
}

func NewService(logger Logger) *Service {
	return &Service{logger: logger}
}

func main() {
	container := godi.New()

	loggerType := reflect.TypeOf((*Logger)(nil)).Elem()

	container.ProvideAs(NewFileLogger, loggerType)
	container.Provide(NewService)

	var service *Service
	err := container.Resolve(&service)
	if err != nil {
		panic(err)
	}

	service.logger.Log("Hello from DI container!")
}