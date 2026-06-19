package model

type Subscription struct {
	ID          string  `json:"id" db:"id"`
	ServiceName string  `json:"service_name" db:"service_name"`
	Price       int     `json:"price" db:"price"`
	UserID      string  `json:"user_id" db:"user_id"`
	StartDate   string  `json:"start_date" db:"start_date"`
	EndDate     *string `json:"end_date,omitempty" db:"end_date"`
}

type FilterParams struct {
	UserID      string `form:"user_id"`
	ServiceName string `form:"service_name"`
	FromDate    string `form:"from_date"`
	ToDate      string `form:"to_date"`
}

type TotalCostResponse struct {
	TotalCost int `json:"total_cost"`
}
