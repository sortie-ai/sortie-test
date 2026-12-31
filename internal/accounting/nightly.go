package accounting

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"example.com/clinic/internal/export"
)

// WriteNightlyFile puts the day's appointments where the accounting import picks them up.
func WriteNightlyFile(dir string, day time.Time, appointments []export.Appointment) error {
	f, err := os.Create(filepath.Join(dir, fmt.Sprintf("appointments-%s.csv", day.Format(time.DateOnly))))
	if err != nil {
		return err
	}
	if err := export.WriteAppointments(f, appointments); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
