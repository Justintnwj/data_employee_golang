package tickethandlers

import (
	"errors"
	"net/http"

	ticketservices "employee-ticket-api/internal/dataemployee/ticket/services"
	models "employee-ticket-api/pkg/dataemployee/models/ticket"

	"github.com/gin-gonic/gin"
)

type TicketHandler struct {
	service *ticketservices.TicketService
}

func NewTicketHandler(service *ticketservices.TicketService) *TicketHandler {
	return &TicketHandler{
		service: service,
	}
}

// POST /ticket
func (h *TicketHandler) CreatedTicket(c *gin.Context) {
	var ticket models.Ticket

	if err := c.ShouldBindJSON(&ticket); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	createdTicket, err := h.service.Create(ticket)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusCreated, createdTicket)
}

// GET /ticket
func (h *TicketHandler) GetAllTicket(c *gin.Context) {
	ticket := h.service.GetAllTicket()

	c.JSON(http.StatusOK, ticket)
}

// GET /tikcet/:id
func (h *TicketHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid ticket ID",
		})
		return
	}

	ticket, err := h.service.GetByID(id)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, ticket)
}

// PUT /ticket/start/:id
func (h *TicketHandler) StartTicket(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid ticket ID",
		})
		return
	}

	updatedTicket, err := h.service.StartTicket(id)

	if err != nil {
		if errors.Is(err, ticketservices.ErrTicketNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, updatedTicket)
}

// PUT /ticket/fixing/:id
func (h *TicketHandler) FixingTicket(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid ticket ID",
		})
		return
	}

	updatedTicket, err := h.service.FixingTicket(id)

	if err != nil {
		if errors.Is(err, ticketservices.ErrTicketNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, updatedTicket)
}

// PUT /ticket/test/:id
func (h *TicketHandler) TestTicket(c *gin.Context) {
	id := c.Param("id")

	var req models.TicketFixing

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "request body tidak valid atau kosong",
		})
		return
	}

	updatedTicket, err := h.service.TestTicket(id, req.Job)

	if err != nil {
		if errors.Is(err, ticketservices.ErrTicketNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, updatedTicket)
}

// PUT /ticket/completed/:id
func (h *TicketHandler) CompletedTicket(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid ticket ID",
		})
		return
	}

	updatedTicket, err := h.service.CompletedTicket(id)

	if err != nil {
		if errors.Is(err, ticketservices.ErrTicketNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, updatedTicket)
}

func TicketRoutes(r *gin.Engine, handler *TicketHandler) {
	tickets := r.Group("/ticket")

	tickets.POST("", handler.CreatedTicket)
	tickets.GET("", handler.GetAllTicket)
	tickets.GET("/:id", handler.GetByID)
	tickets.PUT("/start/:id", handler.StartTicket)
	tickets.PUT("/fixing/:id", handler.FixingTicket)
	tickets.PUT("/test/:id", handler.TestTicket)
	tickets.PUT("/completed/:id", handler.CompletedTicket)
}
