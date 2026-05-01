package main

import (
	"log"

	_ "github.com/joho/godotenv/autoload"

	"github.com/gofiber/fiber/v2"
	"github.com/pisondev/clean-archi/internal/config"
	"github.com/pisondev/clean-archi/internal/database"
	"github.com/pisondev/clean-archi/internal/handler"
	"github.com/pisondev/clean-archi/internal/repository"
	"github.com/pisondev/clean-archi/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgresConnection(cfg)
	if err != nil {
		log.Fatal(err)
	}

	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService)

	app := fiber.New()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "ok",
		})
	})

	app.Post("/users", userHandler.CreateUser)
	app.Get("/users", userHandler.GetUsers)
	app.Get("/users/:id", userHandler.GetUserByID)
	app.Put("/users/:id", userHandler.UpdateUser)
	app.Delete("/users/:id", userHandler.DeleteUser)

	log.Printf("server running on :%s", cfg.AppPort)
	log.Fatal(app.Listen(":" + cfg.AppPort))
}
