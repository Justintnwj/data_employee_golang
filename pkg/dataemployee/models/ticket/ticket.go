package ticketmodels

type TicketFixing struct {
	Job string `json:"job" binding:"required"`
}

type TicketResponse struct {
	TicketID string `json:"ticket_id"`
	Problem  string `json:"problem"`
	Status   string `json:"status"`
}

type Ticket struct {
	TicketID   string `json:"ticket_id"`
	EmployeeID int    `json:"employee_id"`
	Problem    string `json:"problem" binding:"required"`
	Status     string `json:"status"`
}
