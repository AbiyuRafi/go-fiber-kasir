package routes
import (
	"kasir-app/controllers"
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	app.Get("users", controllers.GetUsers)
	app.Post("users", controllers.CreateUser)
	app.Get("users/:id", controllers.GetUserByID)
	app.Put("users/:id", controllers.UpdateUser)
	app.Delete("users/:id", controllers.DeleteUser)
}