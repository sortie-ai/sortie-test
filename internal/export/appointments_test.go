package export

import (
	"bytes"
	"testing"
	"time"
)

func TestWriteAppointments(t *testing.T) {
	var buf bytes.Buffer
	err := WriteAppointments(&buf, []Appointment{{
		Date: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Patient: "Anna Schmidt", Treatment: "Cleaning", Price: "80.00",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("2026-12-01,Anna Schmidt,Cleaning,80.00\n")) {
		t.Errorf("row missing from output: %q", buf.String())
	}
}
