package handler

import (
	"Prog/pkg/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	serv *service.Service
}

func NewHandler(serv *service.Service) *Handler {
	return &Handler{serv: serv}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()

	auth := router.Group("/auth")
	{
		auth.POST("/sign-up", h.signUp)
		auth.POST("/sign-in", h.signIn)
	}

	api := router.Group("/api", h.userIdentity)
	{
		resources := api.Group("/resources")
		{
			resources.POST("/", RoleMiddleware("admin"), h.createResource)
			resources.GET("/", h.getAllResources)
			resources.GET("/:id", h.getResourceById)
			resources.PUT("/:id", RoleMiddleware("admin"), h.updateResource)
			resources.DELETE("/:id", RoleMiddleware("admin"), h.deleteResourceById)
		}

		bookings := api.Group("/bookings")
		{
			bookings.POST("/", h.createBooking)
			bookings.GET("/", RoleMiddleware("admin"), h.getAllBookings)
			bookings.GET("/:id", h.getBookingById)
			bookings.PUT("/:id", h.updateBooking)
			bookings.DELETE("/:id", h.deleteBookingById)
		}

	}

	return router
}
