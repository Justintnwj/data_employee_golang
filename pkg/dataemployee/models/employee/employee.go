package employeemodels

type Employee struct {
	EmployeeID        int    `json:"employee_id"`
	Name              string `json:"name" binding:"required"`
	Age               int    `json:"age"`
	Position          string `json:"position"`
	TotalTicket       int    `json:"total_ticket"`
	IDJsonPlaceholder int    `json:"id_jsonplaceholder"`
}
