package export

import (
	"encoding/csv"
	"io"
	"time"
)

type Appointment struct {
	Date      time.Time
	Patient   string
	Treatment string
	Price     string
}

// WriteAppointments writes the appointments as CSV with a header row.
func WriteAppointments(w io.Writer, appointments []Appointment) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"date", "patient", "treatment", "price"}); err != nil {
		return err
	}
	for _, a := range appointments {
		row := []string{a.Date.Format(time.DateOnly), a.Patient, a.Treatment, a.Price}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
