package handler

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/pisondev/clean-archi/internal/service"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req CreateUserRequest

	if err := c.BodyParser(&req); err != nil {
		return h.errorJSON(c, fiber.StatusBadRequest, "invalid request body")
	}

	user, err := h.userService.CreateUser(service.CreateUserInput{
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		return h.handleServiceError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "user created successfully",
		"data":    user,
	})
}

func (h *UserHandler) GetUsers(c *fiber.Ctx) error {
	users, err := h.userService.GetUsers()
	if err != nil {
		return h.errorJSON(c, fiber.StatusInternalServerError, "failed to get users")
	}

	return c.JSON(fiber.Map{
		"message": "users retrieved successfully",
		"data":    users,
	})
}

func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return h.errorJSON(c, fiber.StatusBadRequest, "invalid user id")
	}

	user, err := h.userService.GetUserByID(id)
	if err != nil {
		return h.handleServiceError(c, err)
	}

	return c.JSON(fiber.Map{
		"message": "user retrieved successfully",
		"data":    user,
	})
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return h.errorJSON(c, fiber.StatusBadRequest, "invalid user id")
	}

	var req UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return h.errorJSON(c, fiber.StatusBadRequest, "invalid request body")
	}

	user, err := h.userService.UpdateUser(id, service.UpdateUserInput{
		Name:  req.Name,
		Email: req.Email,
	})
	if err != nil {
		return h.handleServiceError(c, err)
	}

	return c.JSON(fiber.Map{
		"message": "user updated successfully",
		"data":    user,
	})
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := parseID(c.Params("id"))
	if err != nil {
		return h.errorJSON(c, fiber.StatusBadRequest, "invalid user id")
	}

	if err := h.userService.DeleteUser(id); err != nil {
		return h.handleServiceError(c, err)
	}

	return c.JSON(fiber.Map{
		"message": "user deleted successfully",
	})
}

func (h *UserHandler) handleServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrNameRequired):
		return h.errorJSON(c, fiber.StatusBadRequest, err.Error())

	case errors.Is(err, service.ErrEmailRequired):
		return h.errorJSON(c, fiber.StatusBadRequest, err.Error())

	case errors.Is(err, service.ErrEmailAlreadyUsed):
		return h.errorJSON(c, fiber.StatusConflict, err.Error())

	case errors.Is(err, service.ErrUserNotFound):
		return h.errorJSON(c, fiber.StatusNotFound, err.Error())

	default:
		return h.errorJSON(c, fiber.StatusInternalServerError, "internal server error")
	}
}

func (h *UserHandler) errorJSON(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"message": message,
	})
}

func parseID(raw string) (uint, error) {
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
