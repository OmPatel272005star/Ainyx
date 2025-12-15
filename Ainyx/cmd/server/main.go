package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"

	"ainyx/config"
	"ainyx/db"
	"ainyx/internal/handler"
	"ainyx/internal/repository"
	"ainyx/internal/routes"
)

func main() {
	// LOAD .env
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found (ok for prod)")
	}

	cfg := config.Load()

	// CONNECT POSTGRES
	if err := db.Connect(cfg.DBUrl); err != nil {
		log.Fatal("DB connect error:", err)
	}

	// AUTO CREATE TABLE
	if err := db.Migrate(); err != nil {
		log.Fatal("DB migrate error:", err)
	}

	app := fiber.New()

	repo := &repository.UserRepo{}
	h := handler.NewUserHandler(repo)

	routes.Register(app, h)

	log.Fatal(app.Listen(":3000"))
}
