package service

import (
	"context"
	"time"
)

type watchSample struct {
	at       time.Time
	position int64
}

// RecordWatchTime uses server time, never the initial resume offset. A seek,
// pause or gap establishes a new baseline without backfilling elapsed time.
func (c *Container) RecordWatchTime(ctx context.Context, uid, media, session string, position, duration int64, paused, stopped bool) error {
	if c.Sessions == nil || c.Repo == nil || c.Repo.UserDevice == nil || uid == "" || media == "" || session == "" || validatePlaybackProgress(position, duration) != nil {
		return nil
	}
	s := c.Sessions
	key := uid + "\x00" + media + "\x00" + session
	s.mu.Lock()
	now := s.now()
	if now.Sub(s.watchPrunedAt) >= time.Minute {
		for k, sample := range s.watchSamples {
			if now.Sub(sample.at) > time.Minute {
				delete(s.watchSamples, k)
			}
		}
		s.watchPrunedAt = now
	}
	prev, ok := s.watchSamples[key]
	if stopped || paused {
		delete(s.watchSamples, key)
	} else {
		if s.watchSamples == nil {
			s.watchSamples = make(map[string]watchSample)
		}
		s.watchSamples[key] = watchSample{at: now, position: position}
	}
	s.mu.Unlock()
	elapsed := now.Sub(prev.at)
	advance := position - prev.position
	if paused || !ok || elapsed <= 0 || elapsed > time.Minute || advance <= 0 || advance > 2*elapsed.Milliseconds()+1000 {
		return nil
	}
	// Cap fast playback at real time and avoid crediting long stalls.
	credit := min(elapsed, time.Duration(advance)*time.Millisecond)
	return c.Repo.UserDevice.RecordWatchInterval(ctx, uid, now.Add(-credit), now)
}
