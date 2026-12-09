package models

type TicketFixing struct {
	Job string `json:"job" binding:"required"`
}
