package ticketservices

import (
	"errors"
	"strings"

	employeeservices "employee-ticket-api/internal/dataemployee/employee/services"
	models "employee-ticket-api/pkg/dataemployee/models/ticket"
	"employee-ticket-api/storage"

	"github.com/google/uuid"
)

var (
	ErrInvalidTicket  = errors.New("invalid input ticket data")
	ErrTicketNotFound = errors.New("ticket not found")
)

type TicketService struct {
	store           *storage.TicketStore
	employeeService *employeeservices.EmployeeService
}

func NewTicketService(store *storage.TicketStore, employeeService *employeeservices.EmployeeService) *TicketService {
	return &TicketService{
		store:           store,
		employeeService: employeeService,
	}
}

func (s *TicketService) Create(ticket models.Ticket) (models.TicketResponse, error) {
	ticket.TicketID = uuid.New().String()

	_, err := s.employeeService.GetByID(ticket.EmployeeID)

	if err != nil {
		return models.TicketResponse{}, employeeservices.ErrEmployeeNotFound
	}

	ticket.Status = "OPEN"

	createdTicket := s.store.Create(ticket)

	return models.TicketResponse{
		TicketID: createdTicket.TicketID,
		Problem:  createdTicket.Problem,
		Status:   createdTicket.Status,
	}, nil
}

func (s *TicketService) GetAllTicket() []models.Ticket {
	return s.store.List()
}

func (s *TicketService) GetByID(id string) (models.Ticket, error) {
	employee, exists := s.store.GetByID(id)

	if !exists {
		return models.Ticket{}, employeeservices.ErrEmployeeNotFound
	}

	return employee, nil
}

func (s *TicketService) StartTicket(id string) (models.Ticket, error) {
	ticket, exists := s.store.GetByID(id)

	if !exists {
		return models.Ticket{}, ErrTicketNotFound
	}

	if ticket.Status != "OPEN" && ticket.Status != "BAD" {
		return models.Ticket{}, errors.New("state was wrong")
	}

	updatedTicket, _ := s.store.UpdateStatus(id, "INPROGRESS")

	return updatedTicket, nil
}

func (s *TicketService) FixingTicket(id string) (models.Ticket, error) {
	ticket, exists := s.store.GetByID(id)

	if !exists {
		return models.Ticket{}, ErrTicketNotFound
	}

	if ticket.Status != "INPROGRESS" {
		return models.Ticket{}, errors.New("state was wrong")
	}

	updatedTicket, _ := s.store.UpdateStatus(id, "READY TO TEST")

	return updatedTicket, nil
}

func (s *TicketService) TestTicket(id string, job string) (models.Ticket, error) {
	ticket, exists := s.store.GetByID(id)

	if !exists {
		return models.Ticket{}, ErrTicketNotFound
	}

	if ticket.Status != "READY TO TEST" {
		return models.Ticket{}, errors.New("state was wrong")
	}

	var newStatus string

	if strings.ToLower(job) == "done" {
		newStatus = "GOOD"
	} else {
		newStatus = "BAD"
	}

	updatedTicket, _ := s.store.UpdateStatus(id, newStatus)

	return updatedTicket, nil
}

func (s *TicketService) CompletedTicket(id string) (models.Ticket, error) {
	ticket, exists := s.store.GetByID(id)

	if !exists {
		return models.Ticket{}, ErrTicketNotFound
	}

	if ticket.Status != "GOOD" {
		return models.Ticket{}, errors.New("state was wrong")
	}

	updatedTicket, _ := s.store.UpdateStatus(id, "COMPLETED")

	return updatedTicket, nil
}
