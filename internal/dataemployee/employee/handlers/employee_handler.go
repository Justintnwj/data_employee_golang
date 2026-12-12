package employeehandlers

import (
	"errors"
	"net/http"
	"strconv"

	employeeservices "employee-ticket-api/internal/dataemployee/employee/services"
	models "employee-ticket-api/pkg/dataemployee/models/employee"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type EmployeeHandler struct {
	service *employeeservices.EmployeeService
}

func NewEmployeeHandler(service *employeeservices.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{
		service: service,
	}
}

// POST /employees
func (h *EmployeeHandler) CreateEmployee(c *gin.Context) {
	log.Debug().
		Msg("[EMPLOYEE HANDLER] Create request received")
	var employee models.Employee

	if err := c.ShouldBindJSON(&employee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	createdEmployee, err := h.service.Create(employee)

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, createdEmployee)
}

// GET /employees
func (h *EmployeeHandler) GetEmployees(c *gin.Context) {
	employees := h.service.GetAll()

	c.JSON(http.StatusOK, employees)
}

// GET /employees/:id
func (h *EmployeeHandler) GetEmployeeByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid employee ID",
		})
		return
	}

	employee, err := h.service.GetByID(id)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, employee)
}

// PUT /employees/:id
func (h *EmployeeHandler) UpdateEmployee(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid employee ID",
		})
		return
	}

	var employee models.Employee

	if err := c.ShouldBindJSON(&employee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	err = h.service.Update(id, employee)

	if err != nil {
		if errors.Is(err, employeeservices.ErrEmployeeNotFound) {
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

	employee.EmployeeID = id

	c.JSON(http.StatusOK, employee)
}

// DELETE /employees/:id
func (h *EmployeeHandler) DeleteEmployee(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid employee ID",
		})
		return
	}

	err = h.service.Delete(id)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "employee deleted successfully",
	})
}

func EmployeeRoutes(r *gin.Engine, handler *EmployeeHandler) {
	employees := r.Group("/employees")

	employees.POST("", handler.CreateEmployee)
	employees.GET("", handler.GetEmployees)
	employees.GET("/:id", handler.GetEmployeeByID)
	employees.PUT("/:id", handler.UpdateEmployee)
	employees.DELETE("/:id", handler.DeleteEmployee)
}
