package repository

import (
	"database/sql"
	"sub_aggregator/internal/model"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(sub *model.Subscription) error {
	query := `INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.Exec(query, sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate)
	return err
}

func (r *Repository) GetByID(id string) (*model.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id = $1`
	row := r.db.QueryRow(query, id)
	var sub model.Subscription
	err := row.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &sub, err
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM subscriptions WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *Repository) Update(sub *model.Subscription) error {
	query := `UPDATE subscriptions SET service_name = $1, price = $2, user_id = $3, start_date = $4, end_date = $5 WHERE id = $6`
	_, err := r.db.Exec(query, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, sub.ID)
	return err
}

func (r *Repository) List() ([]model.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var subs []model.Subscription
	for rows.Next() {
		var sub model.Subscription
		if err := rows.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate); err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, nil
}

func (r *Repository) CalculateTotalCost(userID, serviceName, fromDate, toDate string) (int, error) {
	query := `SELECT COALESCE(SUM(price), 0) FROM subscriptions 
	          WHERE user_id = $1 AND service_name = $2 
	          AND TO_DATE(start_date, 'MM-YYYY') <= TO_DATE($3, 'MM-YYYY') 
	          AND (end_date IS NULL OR TO_DATE(end_date, 'MM-YYYY') >= TO_DATE($4, 'MM-YYYY'))`
	var total int
	err := r.db.QueryRow(query, userID, serviceName, toDate, fromDate).Scan(&total)
	return total, err
}
