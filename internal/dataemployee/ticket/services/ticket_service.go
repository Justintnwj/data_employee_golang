package ticketservices

import (
	"errors"
	"strings"

	employeeservices "employee-ticket-api/internal/dataemployee/employee/services"
	dummyjsonadapter "employee-ticket-api/pkg/dataemployee/adapter/dummyjson"
	models "employee-ticket-api/pkg/dataemployee/models/ticket"
	"employee-ticket-api/storage"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

var (
	ErrInvalidTicket  = errors.New("invalid input ticket data")
	ErrTicketNotFound = errors.New("ticket not found")
)

type TicketService struct {
	store            *storage.TicketStore
	employeeService  *employeeservices.EmployeeService
	dummyJsonAdapter *dummyjsonadapter.AdapterImpl
}

func NewTicketService(store *storage.TicketStore, employeeService *employeeservices.EmployeeService, dummyJsonAdapter *dummyjsonadapter.AdapterImpl) *TicketService {
	return &TicketService{
		store:            store,
		employeeService:  employeeService,
		dummyJsonAdapter: dummyJsonAdapter,
	}
}

func (s *TicketService) Create(ticket models.Ticket) (models.TicketResponse, error) {
	log.Debug().
		Msg("[TICKET SERVICE] Create UUID TicketID")
	ticket.TicketID = uuid.New().String()
	log.Debug().
		Str("ticket_id", ticket.TicketID).
		Msg("[TICKET SERVICE] Calling EmployeeService GetByID to check if employee exists")

	responseGetById, err := s.employeeService.GetByID(ticket.EmployeeID)

	if err != nil {
		log.Error().
			Err(err)
		return models.TicketResponse{}, employeeservices.ErrEmployeeNotFound
	}
	log.Debug().
		Int("Response Employee Get Id", responseGetById.EmployeeID).
		Msg("[TICKET SERVICE] Calling Create DummyJsonAdapter")

	var payload dummyjsonadapter.CreatePostProductRequest

	payload.Ticket.OwnerID = responseGetById.EmployeeID
	payload.Ticket.Issue = ticket.Problem

	response, err := s.dummyJsonAdapter.CreatePost(payload)
	if err != nil {
		log.Error().
			Err(err)
		return models.TicketResponse{}, err
	}
	ticket.Status = "OPEN"
	log.Debug().
		Msg("[TICKET SERVICE] Calling Create Ticket")
	createdTicket := s.store.Create(ticket)

	return models.TicketResponse{
		TicketID:               createdTicket.TicketID,
		Problem:                createdTicket.Problem,
		Status:                 createdTicket.Status,
		IDDummyJsonPlaceholder: response.ID,
	}, nil
}

func (s *TicketService) GetAllTicket() []models.Ticket {
	log.Debug().
		Msg("[TICKET SERVICE] Calling GetAllTicket")
	return s.store.List()
}

func (s *TicketService) GetByID(id string) (models.Ticket, error) {
	log.Debug().
		Str("ticket_id", id).
		Msg("[TICKET SERVICE] Calling GetByID")
	employee, exists := s.store.GetByID(id)

	if !exists {
		return models.Ticket{}, employeeservices.ErrEmployeeNotFound
	}

	return employee, nil
}

func (s *TicketService) StartTicket(id string) (models.Ticket, error) {
	ticket, exists := s.store.GetByID(id)
	log.Debug().
		Str("ticket_id", id).
		Msg("[TICKET SERVICE] Calling StartTicket")

	if !exists {
		log.Error().
			Str("ticket_id", id).
			Msg("[TICKET SERVICE] Ticket not found")
		return models.Ticket{}, ErrTicketNotFound
	}

	if ticket.Status != "OPEN" && ticket.Status != "BAD" {
		log.Error().
			Str("ticket_id", id).
			Str("status", ticket.Status).
			Msg("[TICKET SERVICE] Ticket status is not OPEN or BAD")
		return models.Ticket{}, errors.New("state was wrong")
	}

	updatedTicket, _ := s.store.UpdateStatus(id, "INPROGRESS")

	return updatedTicket, nil
}

func (s *TicketService) FixingTicket(id string) (models.Ticket, error) {
	ticket, exists := s.store.GetByID(id)
	log.Debug().
		Str("ticket_id", id).
		Msg("[TICKET SERVICE] Calling FixingTicket")
	if !exists {
		log.Error().
			Str("ticket_id", id).
			Msg("[TICKET SERVICE] Ticket not found")
		return models.Ticket{}, ErrTicketNotFound
	}

	if ticket.Status != "INPROGRESS" {
		log.Error().
			Str("ticket_id", id).
			Str("status", ticket.Status).
			Msg("[TICKET SERVICE] Ticket status is not INPROGRESS")
		return models.Ticket{}, errors.New("state was wrong")
	}

	updatedTicket, _ := s.store.UpdateStatus(id, "READY TO TEST")

	return updatedTicket, nil
}

func (s *TicketService) TestTicket(id string, job string) (models.Ticket, error) {
	ticket, exists := s.store.GetByID(id)
	log.Debug().
		Str("ticket_id", id).
		Str("job", job).
		Msg("[TICKET SERVICE] Calling TestTicket")

	if !exists {
		log.Error().
			Str("ticket_id", id).
			Msg("[TICKET SERVICE] Ticket not found")
		return models.Ticket{}, ErrTicketNotFound
	}
	log.Debug().
		Msg("[TICKET SERVICE] Calling Get DummyJsonAdapter")

	response, err := s.dummyJsonAdapter.GetProduct(ticket.EmployeeID)
	if err != nil {
		return models.Ticket{}, err
	}
	log.Debug().
		Msgf("[TICKET SERVICE] Response Get Product\n\nresponse :\n\n%+v", response)

	if ticket.Status != "READY TO TEST" {
		log.Error().
			Str("ticket_id", id).
			Str("status", ticket.Status).
			Msg("[TICKET SERVICE] Ticket status is not READY TO TEST")
		return models.Ticket{}, errors.New("state was wrong")
	}

	var newStatus string

	if strings.ToLower(job) == "done" {
		newStatus = "GOOD"
	} else {
		newStatus = "BAD"
	}
	log.Debug().
		Str("ticket_id", id).
		Str("new_status", newStatus).
		Msg("[TICKET SERVICE] Updating ticket status")
	updatedTicket, _ := s.store.UpdateStatus(id, newStatus)

	return updatedTicket, nil
}

func (s *TicketService) CompletedTicket(id string) (models.Ticket, error) {
	ticket, exists := s.store.GetByID(id)
	log.Debug().
		Str("ticket_id", id).
		Msg("[TICKET SERVICE] Calling CompletedTicket")
	if !exists {
		log.Error().
			Str("ticket_id", id).
			Msg("[TICKET SERVICE] Ticket not found")
		return models.Ticket{}, ErrTicketNotFound
	}

	if ticket.Status != "GOOD" {
		log.Error().
			Str("ticket_id", id).
			Str("status", ticket.Status).
			Msg("[TICKET SERVICE] Ticket status is not GOOD")
		return models.Ticket{}, errors.New("state was wrong")
	}
	log.Debug().
		Str("ticket_id", id).
		Msg("[TICKET SERVICE] Updating ticket status to COMPLETED")
	updatedTicket, _ := s.store.UpdateStatus(id, "COMPLETED")

	return updatedTicket, nil
}
