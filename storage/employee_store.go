package storage

import (
	"errors"
	"sync"

	models "employee-ticket-api/pkg/dataemployee/models/employee"
)

var ErrEmployeeExists = errors.New("employee ID already exists")

type EmployeeStore struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]models.Employee
}

// Membuat storage baru
func NewEmployeeStore() *EmployeeStore {
	return &EmployeeStore{
		nextID: 1,
		items:  make(map[int]models.Employee),
	}
}

// Create Employee
func (s *EmployeeStore) Create(employee models.Employee) models.Employee {
	s.mu.Lock()
	defer s.mu.Unlock()

	employee.EmployeeID = s.nextID

	s.items[employee.EmployeeID] = employee

	s.nextID++

	return employee
}

// Get All Employee
func (s *EmployeeStore) GetAll() []models.Employee {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.Employee, 0, len(s.items))

	for _, employee := range s.items {
		result = append(result, employee)
	}

	return result
}

// Get Employee By ID
func (s *EmployeeStore) GetByID(id int) (models.Employee, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	employee, exists := s.items[id]

	return employee, exists
}

// Update Employee
func (s *EmployeeStore) Update(id int, employee models.Employee) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.items[id]; !exists {
		return false
	}

	employee.EmployeeID = id
	s.items[id] = employee

	return true
}

// Delete Employee
func (s *EmployeeStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.items[id]; !exists {
		return false
	}

	delete(s.items, id)

	return true
}
