package models

type Ticket struct {
	TicketID   string `json:"ticket_id"`
	EmployeeID int    `json:"employee_id"`
	Problem    string `json:"problem" binding:"required"`
	Status     string `json:"status"`
}
