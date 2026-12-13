package server

import (
	"errors"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     CreateServerRequest
		wantErr bool
	}{
		{"valid", CreateServerRequest{"web-1", "small", "ubuntu-24.04"}, false},
		{"empty name", CreateServerRequest{"", "small", "ubuntu-24.04"}, true},
		{"uppercase name", CreateServerRequest{"Web-1", "small", "ubuntu-24.04"}, true},
		{"starts with digit", CreateServerRequest{"1web", "small", "ubuntu-24.04"}, true},
		{"bad machine type", CreateServerRequest{"web-1", "huge", "ubuntu-24.04"}, true},
		{"missing image", CreateServerRequest{"web-1", "small", ""}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrValidation) {
				t.Errorf("error should wrap ErrValidation, got: %v", err)
			}
		})
	}
}

func TestUpdateValidate(t *testing.T) {
	if err := (UpdateServerRequest{Name: "api-1"}).Validate(); err != nil {
		t.Errorf("valid name: got %v, want nil", err)
	}
	if err := (UpdateServerRequest{Name: "API 1"}).Validate(); err == nil {
		t.Error("invalid name: got nil, want error")
	}
}
