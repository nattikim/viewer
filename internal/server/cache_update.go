package server

import (
	"log"
	"time"
)

func (s *Server) UpdateCache() {
	ticker := time.NewTicker(30 * time.Minute)
	for range ticker.C {
		if err := s.LoadCache(); err != nil {
			log.Println("Background cache update failed:", err)
		} else {
			log.Println("Background cache updated successfully")
		}
	}
}
