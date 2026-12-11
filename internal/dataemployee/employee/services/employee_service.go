package employeeservices

import (
	"errors"
	"strings"

	models "employee-ticket-api/pkg/dataemployee/models/employee"
	"employee-ticket-api/storage"
)

var (
	ErrInvalidEmployee  = errors.New("invalid employee data")
	ErrEmployeeNotFound = errors.New("employee not found")
)

type EmployeeService struct {
	store       *storage.EmployeeStore
	ticketStore *storage.TicketStore
}

func NewEmployeeService(store *storage.EmployeeStore, ticketStore *storage.TicketStore) *EmployeeService {
	return &EmployeeService{
		store:       store,
		ticketStore: ticketStore,
	}
}

func (s *EmployeeService) Create(employee models.Employee) models.Employee {
	employee.Name = strings.TrimSpace(employee.Name)

	employee.TotalTicket = 0

	return s.store.Create(employee)
}

func (s *EmployeeService) UpdateTotalTicket(employee *models.Employee) {
	employee.TotalTicket = s.ticketStore.CountActiveByEmployeeID(employee.EmployeeID)
}

func (s *EmployeeService) GetAll() []models.Employee {
	employees := s.store.GetAll()

	for i := range employees {
		s.UpdateTotalTicket(&employees[i])
	}

	return employees
}

func (s *EmployeeService) GetByID(id int) (models.Employee, error) {
	employee, exists := s.store.GetByID(id)

	if !exists {
		return models.Employee{}, ErrEmployeeNotFound
	}

	s.UpdateTotalTicket(&employee)

	return employee, nil
}

func (s *EmployeeService) Update(id int, employee models.Employee) error {
	employee.Name = strings.TrimSpace(employee.Name)

	if employee.Name == "" || employee.Age < 0 {
		return ErrInvalidEmployee
	}

	updated := s.store.Update(id, employee)

	if !updated {
		return ErrEmployeeNotFound
	}

	return nil
}

func (s *EmployeeService) Delete(id int) error {
	deleted := s.store.Delete(id)

	if !deleted {
		return ErrEmployeeNotFound
	}

	return nil
}
