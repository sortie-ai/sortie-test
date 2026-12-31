package web

import (
	"context"

	"example.com/clinic/internal/export"
)

type MemoryStore map[string][]export.Appointment

func (m MemoryStore) Appointments(_ context.Context, clinicID string) ([]export.Appointment, error) {
	return m[clinicID], nil
}
