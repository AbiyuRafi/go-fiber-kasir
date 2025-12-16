package controllers

import (
	"github.com/gofiber/fiber/v2"
	"kasir-app/config"
	"kasir-app/models"
	"kasir-app/utils"
	"strconv"
)

func isValidRole(role models.UserRole) bool {
	return role == models.RoleAdmin || role == models.RoleStaff
}

func GetUsers(c *fiber.Ctx) error {
	var users []models.User
	config.DB.Find(&users)
	return c.JSON(users)
}

func CreateUser(c *fiber.Ctx) error {
	user := new(models.User)
	if err := c.BodyParser(user); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "invalid request body",
		})
	}
	if user.Name == "" || user.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"message": "name & password wajib diisi",
		})
	}

	hashedPassword, err := utils.HashPassword(user.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "gagal hash password",
		})
	}
	user.Password = hashedPassword

	if user.Role == "" {
		user.Role = models.RoleStaff
	}

	if !isValidRole(user.Role) {
		return c.Status(400).JSON(fiber.Map{
			"message": "role harus admin atau staff",
		})
	}

	if err := config.DB.Create(user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"message": "gagal create user",
			"error":   err.Error(),
		})
	}
	return c.JSON(user)
}

func GetUserByID(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var user models.User

	if err := config.DB.First(&user, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "user not found",
		})
	}

	return c.JSON(user)
}

func UpdateUser(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var user models.User

	if err := config.DB.First(&user, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "user not found",
		})
	}

	body := new(models.User)
	c.BodyParser(body)

	if body.Name != "" {
		user.Name = body.Name
	}
	if body.Password != "" {
		user.Password = body.Password
	}
	if body.Role != "" {
		if !isValidRole(body.Role) {
			return c.Status(400).JSON(fiber.Map{
				"message": "role tidak valid",
			})
		}
		user.Role = body.Role
	}

	if body.Email != nil {
		user.Email = body.Email
	}

	config.DB.Save(&user)
	return c.JSON(user)
}

func DeleteUser(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	var user models.User

	if err := config.DB.First(&user, id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"message": "user not found",
		})
	}

	config.DB.Delete(&user)
	return c.JSON(fiber.Map{
		"message": "user deleted",
	})
}
