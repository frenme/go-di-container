package main

import (
	"fmt"
	"godi/pkg/godi"
)

type Config struct {
	DatabaseURL string
	Port        int
}

type Database struct {
	URL string
}

type UserRepository struct {
	db *Database
}

type UserService struct {
	repo *UserRepository
}

func NewConfig() *Config {
	return &Config{
		DatabaseURL: "postgres://localhost:5432/mydb",
		Port:        8080,
	}
}

func NewDatabase(cfg *Config) *Database {
	return &Database{
		URL: cfg.DatabaseURL,
	}
}

func NewUserRepository(db *Database) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func NewUserService(repo *UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func main() {
	container := godi.New()

	container.Provide(NewConfig)
	container.Provide(NewDatabase)
	container.Provide(NewUserRepository)
	container.Provide(NewUserService)

	var userService *UserService
	err := container.Resolve(&userService)
	if err != nil {
		panic(err)
	}

	fmt.Printf("UserService created with DB URL: %s\n", userService.repo.db.URL)

	service2, err := container.ResolveByType(godi.TypeOf[*UserService]())
	if err != nil {
		panic(err)
	}

	fmt.Printf("Same instance? %t\n", userService == service2.(*UserService))

	container.Invoke(func(cfg *Config, db *Database) {
		fmt.Printf("Invoked with Config.Port: %d, DB.URL: %s\n", cfg.Port, db.URL)
	})
}