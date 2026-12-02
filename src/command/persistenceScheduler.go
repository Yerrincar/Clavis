package command

import (
	"Clavis/src/persistence"
	"context"
	"errors"
	"log"
	"time"
)

func (s *Service) StartSnapshotCycle(ctx context.Context) {
	ticker := time.NewTicker(s.SnapshotInterval)

	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.startBackgroundSnapshot()
			}
		}
	}()
}

func (s *Service) startBackgroundSnapshot() error {
	if !s.saveMu.TryLock() {
		return errors.New("save in progress")
	}
	go func() {
		defer s.saveMu.Unlock()
		snapshot := s.Store.Snapshot()
		if err := persistence.Save(s.SnapshotPath, snapshot); err != nil {
			log.Printf("error saving snapshot: %v", err)
		}
	}()
	log.Printf("background snapshot started")
	return nil
}
