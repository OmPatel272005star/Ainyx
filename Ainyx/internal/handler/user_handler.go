package handler

import (
	"strconv"
   
	"github.com/gofiber/fiber/v2"
	"github.com/go-playground/validator/v10"

	"ainyx/internal/models"
	"ainyx/internal/repository"
	"ainyx/internal/service"
)

type UserHandler struct {
	repo *repository.UserRepo
}

func NewUserHandler(r *repository.UserRepo) *UserHandler {
	return &UserHandler{r}
}

var validate = validator.New()

func (h *UserHandler) Create(c *fiber.Ctx) error {
	var u models.User
	if err := c.BodyParser(&u); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body. DOB must be in YYYY-MM-DD format",
			"details": err.Error(),
		})
	}
	if err := validate.Struct(u); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Validation failed",
			"details": err.Error(),
		})
	}

	user, err := h.repo.Create(c.Context(), u)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to create user",
			"details": err.Error(),
		})
	}
	return c.JSON(user)
}

func (h *UserHandler) Get(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	user, err := h.repo.GetByID(c.Context(), id)
	if err != nil {
		return c.SendStatus(404)
	}

	user.Age = service.CalculateAge(user.DOB.Time)
	return c.JSON(user)
}
func (h *UserHandler) List(c *fiber.Ctx) error {
	users, err := h.repo.List(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch users",
			"details": err.Error(),
		})
	}

	for i := range users {
		users[i].Age = service.CalculateAge(users[i].DOB.Time)
	}

	return c.JSON(users)
}
func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))

	err := h.repo.Delete(c.Context(), id)
	if err != nil {
		return c.SendStatus(404)
	}

	return c.SendStatus(204) // ✅ No Content
}
