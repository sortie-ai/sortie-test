package accounting

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"example.com/clinic/internal/export"
)

func TestWriteNightlyFileHasNoBOM(t *testing.T) {
	dir := t.TempDir()
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	err := WriteNightlyFile(dir, day, []export.Appointment{{
		Date: day, Patient: "Jörg Müller", Treatment: "Cleaning", Price: "80.00",
	}})
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(dir, "appointments-2026-12-01.csv"))
	if err != nil {
		t.Fatal(err)
	}
	want := "date,patient,treatment,price\n2026-12-01,Jörg Müller,Cleaning,80.00\n"
	if string(got) != want {
		t.Errorf("file = %q, want %q", got, want)
	}
}
