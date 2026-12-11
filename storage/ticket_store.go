package storage

import (
	"sync"

	models "employee-ticket-api/pkg/dataemployee/models/ticket"
)

type TicketStore struct {
	mu    sync.RWMutex
	items map[string]models.Ticket
}

func NewTicketStore() *TicketStore {
	return &TicketStore{
		items: make(map[string]models.Ticket),
	}
}

func (s *TicketStore) Create(ticket models.Ticket) models.Ticket {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items[ticket.TicketID] = ticket

	return ticket
}

func (s *TicketStore) List() []models.Ticket {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tickets := make([]models.Ticket, 0, len(s.items))

	for _, ticket := range s.items {
		tickets = append(tickets, ticket)
	}

	return tickets
}

func (s *TicketStore) GetByID(id string) (models.Ticket, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ticket, exists := s.items[id]
	return ticket, exists
}

func (s *TicketStore) UpdateStatus(id string, newStatus string) (models.Ticket, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ticket, exists := s.items[id]

	if !exists {
		return models.Ticket{}, false
	}

	ticket.Status = newStatus
	s.items[id] = ticket

	return ticket, true
}

func (s *TicketStore) CountActiveByEmployeeID(employeeID int) int {
	tickets := s.List()

	count := 0

	for _, ticket := range tickets {
		if ticket.EmployeeID == employeeID && ticket.Status != "COMPLETED" {
			count++
		}
	}

	return count
}
