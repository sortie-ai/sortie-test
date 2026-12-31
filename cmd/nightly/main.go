package main

import (
	"log"
	"os"
	"time"

	"example.com/clinic/internal/accounting"
)

func main() {
	if err := accounting.WriteNightlyFile(os.Args[1], time.Now(), nil); err != nil {
		log.Fatal(err)
	}
}
