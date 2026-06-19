package service

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"regexp"
	"sub_aggregator/internal/model"
)

type Repository interface {
	Create(sub *model.Subscription) error
	GetByID(id string) (*model.Subscription, error)
	Delete(id string) error
	Update(sub *model.Subscription) error
	List() ([]model.Subscription, error)
	CalculateTotalCost(userID, serviceName, fromDate, toDate string) (int, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func validateDateFormat(date string) bool {
	return regexp.MustCompile(`^(0[1-9]|1[0-2])-[0-9]{4}$`).MatchString(date)
}

func pseudoUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func (s *Service) CreateSubscription(sub *model.Subscription) error {
	log.Printf("[INFO] Service: Creating subscription for user: %s", sub.UserID)
	if !validateDateFormat(sub.StartDate) || (sub.EndDate != nil && !validateDateFormat(*sub.EndDate)) {
		return errors.New("invalid date format, must be MM-YYYY")
	}
	sub.ID = pseudoUUID()
	return s.repo.Create(sub)
}

func (s *Service) GetSubscription(id string) (*model.Subscription, error) {
	return s.repo.GetByID(id)
}

func (s *Service) DeleteSubscription(id string) error {
	return s.repo.Delete(id)
}

func (s *Service) UpdateSubscription(sub *model.Subscription) error {
	if !validateDateFormat(sub.StartDate) || (sub.EndDate != nil && !validateDateFormat(*sub.EndDate)) {
		return errors.New("invalid date format, must be MM-YYYY")
	}
	return s.repo.Update(sub)
}

func (s *Service) ListSubscriptions() ([]model.Subscription, error) {
	return s.repo.List()
}

func (s *Service) GetTotalCost(userID, serviceName, fromDate, toDate string) (int, error) {
	if userID == "" || serviceName == "" || fromDate == "" || toDate == "" {
		return 0, errors.New("missing required filter fields")
	}
	if !validateDateFormat(fromDate) || !validateDateFormat(toDate) {
		return 0, errors.New("invalid date format, must be MM-YYYY")
	}
	return s.repo.CalculateTotalCost(userID, serviceName, fromDate, toDate)
}
