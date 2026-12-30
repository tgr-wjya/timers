package timer

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

type CallbackFunc func(t *Timer, event string)

type Engine struct {
	mu       sync.RWMutex
	timers   map[int]*Timer
	nextID   int
	callback CallbackFunc
	stopOnce sync.Once
	stopChan chan struct{}
}

func cloneTimer(t *Timer) *Timer {
	if t == nil {
		return nil
	}
	cp := *t
	if t.Tags != nil {
		cp.Tags = make([]string, len(t.Tags))
		copy(cp.Tags, t.Tags)
	}
	if t.EndedAt != nil {
		ended := *t.EndedAt
		cp.EndedAt = &ended
	}
	return &cp
}

func NewEngine(cb CallbackFunc) *Engine {
	return &Engine{
		timers:   make(map[int]*Timer),
		nextID:   1,
		callback: cb,
		stopChan: make(chan struct{}),
	}
}

func (e *Engine) Restore(timers []*Timer) {
	e.mu.Lock()
	defer e.mu.Unlock()

	for _, t := range timers {
		cp := cloneTimer(t)
		e.timers[cp.ID] = cp
		if cp.ID >= e.nextID {
			e.nextID = cp.ID + 1
		}
	}
}

func (e *Engine) SetNextID(id int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if id > e.nextID {
		e.nextID = id
	}
}

func (e *Engine) Start(title string, duration time.Duration, category Category, tags []string, mute bool) *Timer {
	e.mu.Lock()
	now := time.Now()
	if category == "" {
		category = CategoryGeneral
	}
	if title == "" {
		title = fmt.Sprintf("Timer #%d", e.nextID)
	}

	var tagsCopy []string
	if tags != nil {
		tagsCopy = make([]string, len(tags))
		copy(tagsCopy, tags)
	}

	t := &Timer{
		ID:        e.nextID,
		Title:     title,
		Category:  category,
		Duration:  duration,
		StartedAt: now,
		TargetEnd: now.Add(duration),
		Status:    StatusRunning,
		Tags:      tagsCopy,
		Mute:      mute,
	}

	e.timers[t.ID] = t
	e.nextID++
	cp := cloneTimer(t)
	e.mu.Unlock()

	if e.callback != nil {
		go e.callback(cloneTimer(cp), "started")
	}

	return cp
}

func (e *Engine) Pause(id int) (*Timer, error) {
	e.mu.Lock()
	t, ok := e.timers[id]
	if !ok {
		e.mu.Unlock()
		return nil, fmt.Errorf("timer #%d not found", id)
	}
	if t.Status != StatusRunning {
		status := t.Status
		e.mu.Unlock()
		return nil, fmt.Errorf("timer #%d is not running (status: %s)", id, status)
	}

	now := time.Now()
	rem := t.TargetEnd.Sub(now)
	if rem < 0 {
		rem = 0
	}
	t.RemainingWhenPaused = rem
	t.Status = StatusPaused
	cp := cloneTimer(t)
	e.mu.Unlock()

	if e.callback != nil {
		go e.callback(cloneTimer(cp), "paused")
	}

	return cp, nil
}

func (e *Engine) Resume(id int) (*Timer, error) {
	e.mu.Lock()
	t, ok := e.timers[id]
	if !ok {
		e.mu.Unlock()
		return nil, fmt.Errorf("timer #%d not found", id)
	}
	if t.Status != StatusPaused {
		status := t.Status
		e.mu.Unlock()
		return nil, fmt.Errorf("timer #%d is not paused (status: %s)", id, status)
	}

	now := time.Now()
	t.TargetEnd = now.Add(t.RemainingWhenPaused)
	t.Status = StatusRunning
	t.RemainingWhenPaused = 0
	cp := cloneTimer(t)
	e.mu.Unlock()

	if e.callback != nil {
		go e.callback(cloneTimer(cp), "resumed")
	}

	return cp, nil
}

func (e *Engine) Cancel(id int) (*Timer, error) {
	e.mu.Lock()
	t, ok := e.timers[id]
	if !ok {
		e.mu.Unlock()
		return nil, fmt.Errorf("timer #%d not found", id)
	}
	if t.Status == StatusCompleted || t.Status == StatusCancelled {
		status := t.Status
		e.mu.Unlock()
		return nil, fmt.Errorf("timer #%d is already %s", id, status)
	}

	now := time.Now()
	t.Status = StatusCancelled
	t.EndedAt = &now
	cp := cloneTimer(t)
	e.mu.Unlock()

	if e.callback != nil {
		go e.callback(cloneTimer(cp), "cancelled")
	}

	return cp, nil
}

func (e *Engine) Get(id int) (*Timer, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	t, ok := e.timers[id]
	if !ok {
		return nil, false
	}
	return cloneTimer(t), true
}

func (e *Engine) List() []*Timer {
	e.mu.RLock()
	defer e.mu.RUnlock()

	list := make([]*Timer, 0, len(e.timers))
	for _, t := range e.timers {
		list = append(list, cloneTimer(t))
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].ID < list[j].ID
	})

	return list
}

func (e *Engine) Tick(now time.Time) []*Timer {
	e.mu.Lock()
	var expired []*Timer
	for _, t := range e.timers {
		if t.Status == StatusRunning && !now.Before(t.TargetEnd) {
			ended := now
			t.Status = StatusCompleted
			t.EndedAt = &ended
			expired = append(expired, cloneTimer(t))
		}
	}
	e.mu.Unlock()

	if e.callback != nil {
		for _, t := range expired {
			e.callback(cloneTimer(t), "completed")
		}
	}

	return expired
}

func (e *Engine) Stop() {
	e.stopOnce.Do(func() {
		close(e.stopChan)
	})
}
