package models

type TicketResponse struct {
	TicketID string `json:"ticket_id"`
	Problem  string `json:"problem"`
	Status   string `json:"status"`
}
