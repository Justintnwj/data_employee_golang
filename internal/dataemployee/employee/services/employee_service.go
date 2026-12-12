package employeeservices

import (
	"errors"
	"strings"

	"employee-ticket-api/pkg/dataemployee/adapter/jsonplaceholder"
	models "employee-ticket-api/pkg/dataemployee/models/employee"
	"employee-ticket-api/storage"

	"github.com/rs/zerolog/log"
)

var (
	ErrInvalidEmployee  = errors.New("invalid employee data")
	ErrEmployeeNotFound = errors.New("employee not found")
)

type EmployeeService struct {
	store                  *storage.EmployeeStore
	ticketStore            *storage.TicketStore
	jsonPlaceholderAdapter *jsonplaceholder.AdapterImpl
}

func NewEmployeeService(store *storage.EmployeeStore,
	ticketStore *storage.TicketStore,
	jsonPlaceholderAdapter *jsonplaceholder.AdapterImpl) *EmployeeService {
	return &EmployeeService{
		store:                  store,
		ticketStore:            ticketStore,
		jsonPlaceholderAdapter: jsonPlaceholderAdapter,
	}
}

func (s *EmployeeService) Create(employee models.Employee) (models.Employee, error) {

	log.Debug().
		Str("name", employee.Name).
		Msg("[EMPLOYEE SERVICE] Calling JSONPlaceholder")
	employee.Name = strings.TrimSpace(employee.Name)
	employee.Position = strings.TrimSpace(employee.Position)

	if employee.Name == "" || employee.Age < 0 {
		log.Debug().
			Str("name", employee.Name).
			Int("age", employee.Age).
			Msg("[EMPLOYEE SERVICE] Name is empty or age is negative, returning error")
		return models.Employee{}, ErrInvalidEmployee
	}

	var payload jsonplaceholder.CreatePostRequest

	payload.Data.Name = employee.Name
	payload.Data.Role = employee.Position

	response, err := s.jsonPlaceholderAdapter.CreatePost(payload)
	if err != nil {
		log.Error().
			Err(err)
		return models.Employee{}, err
	}
	employee.IDJsonPlaceholder = response.ID
	employee.TotalTicket = 0

	createdEmployee := s.store.Create(employee)

	log.Debug().
		Int("employee_id", createdEmployee.EmployeeID).
		Int("jsonplaceholder_id", response.ID).
		Msg("[EMPLOYEE SERVICE] Employee created successfully")
	return createdEmployee, nil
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
