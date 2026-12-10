package routes

import (
	"employee-ticket-api/handlers"

	"github.com/gin-gonic/gin"
)

func TicketRoutes(r *gin.Engine, handler *handlers.TicketHandler) {
	tickets := r.Group("/ticket")

	tickets.POST("", handler.CreatedTicket)
	tickets.GET("", handler.GetAllTicket)
	tickets.GET("/:id", handler.GetByID)
	tickets.PUT("/start/:id", handler.StartTicket)
	tickets.PUT("/fixing/:id", handler.FixingTicket)
	tickets.PUT("/test/:id", handler.TestTicket)
	tickets.PUT("/completed/:id", handler.CompletedTicket)
}
