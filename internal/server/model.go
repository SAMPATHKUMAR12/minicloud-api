package server // Package server defines what a server is and the rules it must follow.
// It knows nothing about HTTP or storage.

import (
	"errors"
	"fmt"
	"regexp"
	"time"
)

// Domain errors. Other layers check for these with errors.Is.
var (
	ErrNotFound   = errors.New("server not found")
	ErrConflict   = errors.New("server name already exists")
	ErrValidation = errors.New("validation failed")
)

// Server is a virtual machine in a project, as returned by the API.
type Server struct {
	ID          string    `json:"id"`
	ProjectID   string    `json:"projectId"`
	Name        string    `json:"name"`
	MachineType string    `json:"machineType"`
	Image       string    `json:"image"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// CreateServerRequest is what a client may send to create a server.
type CreateServerRequest struct {
	Name        string `json:"name"`
	MachineType string `json:"machineType"`
	Image       string `json:"image"`
}

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,62}$`)

var validMachineTypes = map[string]bool{
	"small":  true,
	"medium": true,
	"large":  true,
}

// Validate checks the request against the business rules.
func (r CreateServerRequest) Validate() error {
	if err := validateName(r.Name); err != nil {
		return err
	}
	if !validMachineTypes[r.MachineType] {
		return fmt.Errorf("%w: machineType must be small, medium or large",
			ErrValidation)
	}
	if r.Image == "" {
		return fmt.Errorf("%w: image is required", ErrValidation)
	}
	return nil
}

// UpdateServerRequest is what a client may send to change a server.
// For now, only the name can be changed.
type UpdateServerRequest struct {
	Name string `json:"name"`
}

// Validate checks the update request against the business rules.
func (r UpdateServerRequest) Validate() error {
	return validateName(r.Name)
}

// validateName is shared by Create and Update, so the rule lives in one place.
func validateName(name string) error {
	if !namePattern.MatchString(name) {
		return fmt.Errorf("%w: name must be 1-63 lowercase letters, digits or '-', "+
			"starting with a letter", ErrValidation)
	}
	return nil
}
