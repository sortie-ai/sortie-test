package main

import (
	"log"
	"net/http"

	"example.com/clinic/internal/web"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /clinics/{clinic}/appointments.csv", web.DownloadAppointments(web.MemoryStore{}))
	log.Fatal(http.ListenAndServe(":8080", mux))
}
