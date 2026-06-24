package server

import (
	"log"
	"time"
)

func (s *Server) UpdateData() {
	ticker := time.NewTicker(30 * time.Minute)
	for range ticker.C {
		if err := s.LoadData(); err != nil {
			log.Println("Background cache update failed:", err)
		}
	}
}
