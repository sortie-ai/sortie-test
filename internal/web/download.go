package web

import (
	"context"
	"log"
	"net/http"

	"example.com/clinic/internal/export"
)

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
		if err := export.WriteAppointments(w, appointments); err != nil {
			log.Printf("write appointments csv: %v", err)
		}
	}
}
