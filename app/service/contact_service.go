package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"strings"
	"time"

	"github.com/ShiranaiZo/template-golang/app/database/dto"
	"github.com/ShiranaiZo/template-golang/app/database/model"
	"github.com/ShiranaiZo/template-golang/app/repository"
	"github.com/oklog/ulid/v2"
)

type ContactService interface {
	Create(ctx context.Context, req dto.CreateContactRequest) (*model.Contact, error)
	GetAll(ctx context.Context) ([]model.Contact, error)
	GetByID(ctx context.Context, id string) (*model.Contact, error)
	UpdateStatus(ctx context.Context, id string, req dto.UpdateContactStatusRequest) (*model.Contact, error)
	Delete(ctx context.Context, id string) error
}

type contactService struct {
	repo repository.ContactRepository
}

func NewContactService(repo repository.ContactRepository) ContactService {
	return &contactService{repo: repo}
}

func (s *contactService) Create(ctx context.Context, req dto.CreateContactRequest) (*model.Contact, error) {
	active, err := s.repo.FindActiveByEmailOrWhatsapp(ctx, req.Email, req.WhatsappNumber)
	if err != nil {
		return nil, fmt.Errorf("error checking unique constraint: %w", err)
	}
	if active != nil {
		return nil, errors.New("you have an active/ongoing contact submission under this email or WhatsApp number")
	}

	if !s.isRealEmail(req.Email) {
		return nil, errors.New("the email domain is invalid or cannot receive emails")
	}

	entropy := ulid.Monotonic(rand.New(rand.NewSource(time.Now().UnixNano())), 0)
	id, err := ulid.New(ulid.Timestamp(time.Now()), entropy)
	if err != nil {
		return nil, fmt.Errorf("failed to generate ULID: %w", err)
	}

	contact := &model.Contact{
		ID:             id.String(),
		Name:           req.Name,
		Email:          req.Email,
		WhatsappNumber: req.WhatsappNumber,
		Subject:        req.Subject,
		Message:        req.Message,
		Status:         model.StatusPending,
	}

	if err := s.repo.Create(ctx, contact); err != nil {
		return nil, err
	}

	return contact, nil
}

func (s *contactService) GetAll(ctx context.Context) ([]model.Contact, error) {
	return s.repo.GetAll(ctx)
}

func (s *contactService) GetByID(ctx context.Context, id string) (*model.Contact, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *contactService) UpdateStatus(ctx context.Context, id string, req dto.UpdateContactStatusRequest) (*model.Contact, error) {
	contact, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	contact.Status = model.ContactStatus(req.Status)
	if err := s.repo.Update(ctx, contact); err != nil {
		return nil, err
	}
	return contact, nil
}

func (s *contactService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *contactService) isRealEmail(email string) bool {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}
	domain := parts[1]

	// Check for MX records
	mx, err := net.LookupMX(domain)
	if err != nil || len(mx) == 0 {
		// If MX lookup fails, fall back to A record check as some mail servers don't use MX
		ips, err := net.LookupIP(domain)
		if err != nil || len(ips) == 0 {
			return false
		}
	}
	return true
}
