package birdnet

import (
	"sync"
	"time"
)

type detCacheEntry struct {
	dets []Detection
	at   time.Time
}

type cacheState struct {
	mu          sync.Mutex
	dets        map[string]detCacheEntry
	species     []SpeciesSummary
	speciesAt   time.Time
	streams     []StreamStatus
	streamsAt   time.Time
	location    Location
	locationSet bool
	locationAt  time.Time
}

func newCacheState() *cacheState {
	return &cacheState{
		dets: make(map[string]detCacheEntry),
	}
}

func (cs *cacheState) invalidateAll() {
	cs.mu.Lock()
	cs.dets = make(map[string]detCacheEntry)
	cs.species = nil
	cs.speciesAt = time.Time{}
	cs.streams = nil
	cs.streamsAt = time.Time{}
	cs.locationSet = false
	cs.locationAt = time.Time{}
	cs.mu.Unlock()
}

func (cs *cacheState) invalidateDetections() {
	cs.mu.Lock()
	cs.dets = make(map[string]detCacheEntry)
	cs.speciesAt = time.Time{}
	cs.mu.Unlock()
}
