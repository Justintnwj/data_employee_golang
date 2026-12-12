package main

import (
	employeehandlers "employee-ticket-api/internal/dataemployee/employee/handlers"
	employeeservices "employee-ticket-api/internal/dataemployee/employee/services"
	tickethandlers "employee-ticket-api/internal/dataemployee/ticket/handlers"
	ticketservices "employee-ticket-api/internal/dataemployee/ticket/services"

	config "employee-ticket-api/internal/configs"
	dummyjsonadapter "employee-ticket-api/pkg/dataemployee/adapter/dummyjson"
	jsonplaceholderadapter "employee-ticket-api/pkg/dataemployee/adapter/jsonplaceholder"
	"employee-ticket-api/storage"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load Config
	cfg, err := config.LoadConfig("config/config.json")
	if err != nil {
		panic(err)
	}

	// Initialize Adapter
	jsonAdapter := jsonplaceholderadapter.NewAdapter(cfg)
	dummyJsonAdapter := dummyjsonadapter.NewAdapter(cfg)
	// Initialize Storage
	employeeStore := storage.NewEmployeeStore()
	ticketStore := storage.NewTicketStore()

	// Initialize Service
	employeeService := employeeservices.NewEmployeeService(
		employeeStore,
		ticketStore,
		jsonAdapter,
	)

	ticketService := ticketservices.NewTicketService(
		ticketStore,
		employeeService,
		dummyJsonAdapter,
	)

	// Initialize Handler
	employeeHandler := employeehandlers.NewEmployeeHandler(employeeService)
	ticketHandler := tickethandlers.NewTicketHandler(ticketService)

	// Initialize Gin
	r := gin.Default()

	// Register Routes
	employeehandlers.EmployeeRoutes(r, employeeHandler)
	tickethandlers.TicketRoutes(r, ticketHandler)

	// Run Server
	r.Run(":8080")
}
