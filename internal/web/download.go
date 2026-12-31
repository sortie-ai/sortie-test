package web

import (
	"context"
	"io"
	"log"
	"net/http"

	"example.com/clinic/internal/export"
)

// Without a byte order mark, Excel on Windows does not read the file as UTF-8.
const utf8BOM = "\uFEFF"

type AppointmentStore interface {
	Appointments(ctx context.Context, clinicID string) ([]export.Appointment, error)
}

// DownloadAppointments serves the file behind the "Download CSV" button.
func DownloadAppointments(store AppointmentStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		appointments, err := store.Appointments(r.Context(), r.PathValue("clinic"))
		if err != nil {
			http.Error(w, "could not load appointments", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="appointments.csv"`)
		if _, err := io.WriteString(w, utf8BOM); err != nil {
			log.Printf("write appointments csv: %v", err)
			return
		}
		if err := export.WriteAppointments(w, appointments); err != nil {
			log.Printf("write appointments csv: %v", err)
		}
	}
}
