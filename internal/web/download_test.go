package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDownloadAppointmentsStartsWithBOM(t *testing.T) {
	store := MemoryStore{"c1": {{
		Date: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Patient: "Jörg Müller", Treatment: "Cleaning", Price: "80.00",
	}}}
	req := httptest.NewRequest(http.MethodGet, "/clinics/c1/appointments.csv", nil)
	req.SetPathValue("clinic", "c1")
	rec := httptest.NewRecorder()

	DownloadAppointments(store)(rec, req)

	want := "\xEF\xBB\xBFdate,patient,treatment,price\n2026-12-01,Jörg Müller,Cleaning,80.00\n"
	if got := rec.Body.String(); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestDownloadAppointmentsWithoutAppointments(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/clinics/c1/appointments.csv", nil)
	req.SetPathValue("clinic", "c1")
	rec := httptest.NewRecorder()

	DownloadAppointments(MemoryStore{"c1": {}})(rec, req)

	want := "\xEF\xBB\xBFdate,patient,treatment,price\n"
	if got := rec.Body.String(); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}
