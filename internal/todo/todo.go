// Package todo implements a lightweight, priority-sorted task list with
// optional per-task timer durations and atomic JSON persistence.
package todo

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// MinMinutes and MaxMinutes bound an optional per-task timer duration.
	MinMinutes = 1
	MaxMinutes = 999
)

var (
	// ErrEmptyTitle is returned when adding or editing a task with a blank title.
	ErrEmptyTitle = errors.New("task title cannot be empty")
	// ErrInvalidMinutes is returned when minutes is not 0 or in [MinMinutes, MaxMinutes].
	ErrInvalidMinutes = errors.New("minutes must be 0 or between 1 and 999")
	// ErrNotFound is returned when modifying a task ID that does not exist.
	ErrNotFound = errors.New("task not found")
)

// Priority ranks task importance from Low (1) to High (3).
type Priority int

const (
	PriorityLow    Priority = 1
	PriorityMedium Priority = 2
	PriorityHigh   Priority = 3
)

// String returns the compact uppercase label for p.
func (p Priority) String() string {
	switch p {
	case PriorityHigh:
		return "HIGH"
	case PriorityLow:
		return "LOW"
	default:
		return "MED"
	}
}

// Next cycles Medium → High → Low → Medium.
func (p Priority) Next() Priority {
	switch p {
	case PriorityMedium:
		return PriorityHigh
	case PriorityHigh:
		return PriorityLow
	default:
		return PriorityMedium
	}
}

func normalizePriority(p Priority) Priority {
	switch p {
	case PriorityLow, PriorityMedium, PriorityHigh:
		return p
	default:
		return PriorityMedium
	}
}

// SortMode determines how List.Items orders tasks.
type SortMode int

const (
	// SortPriority orders incomplete before done, then High → Med → Low, then oldest first.
	SortPriority SortMode = iota
	// SortCreated orders tasks chronologically by creation time / ID.
	SortCreated
)

// String returns the display label for s.
func (s SortMode) String() string {
	if s == SortCreated {
		return "ADDED"
	}
	return "IMPORTANCE"
}

// Task is a single todo item.
type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	Priority  Priority  `json:"priority"`
	Minutes   int       `json:"minutes,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// ParseTaskMinutes validates a user-entered minute string.
// "0" clears the task timer; 1–999 attaches a timer duration in minutes.
func ParseTaskMinutes(raw string) (int, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, ErrInvalidMinutes
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, ErrInvalidMinutes
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 || n > MaxMinutes {
		return 0, ErrInvalidMinutes
	}
	return n, nil
}

// DefaultStorePath returns the default XDG-compliant JSON path for todos.
func DefaultStorePath() string {
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "uclock", "todos.json")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".", "todos.json")
	}
	return filepath.Join(home, ".config", "uclock", "todos.json")
}

// Option customises a List created with New.
type Option func(*List)

// WithStorePath sets the JSON file path used by Load and Save.
// An empty path keeps the list strictly in memory.
func WithStorePath(path string) Option {
	return func(l *List) {
		l.storePath = path
	}
}

// WithClock overrides the time source (used in tests).
func WithClock(now func() time.Time) Option {
	return func(l *List) {
		if now != nil {
			l.now = now
		}
	}
}

// List manages tasks with priority sorting and optional JSON persistence.
// It is safe for concurrent use.
type List struct {
	mu        sync.Mutex
	now       func() time.Time
	storePath string
	sortMode  SortMode
	nextID    int
	tasks     []Task
}

// New creates a new empty List.
func New(opts ...Option) *List {
	l := &List{
		now:      time.Now,
		sortMode: SortPriority,
		nextID:   1,
	}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

// Add appends a new task after validating title and minutes.
func (l *List) Add(title string, prio Priority, minutes int) (Task, error) {
	clean := strings.TrimSpace(title)
	if clean == "" {
		return Task{}, ErrEmptyTitle
	}
	if minutes != 0 && (minutes < MinMinutes || minutes > MaxMinutes) {
		return Task{}, ErrInvalidMinutes
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	t := Task{
		ID:        l.nextID,
		Title:     clean,
		Priority:  normalizePriority(prio),
		Minutes:   minutes,
		CreatedAt: l.now(),
	}
	l.nextID++
	l.tasks = append(l.tasks, t)
	return t, nil
}

// Edit updates an existing task's title, priority, and optional timer duration.
func (l *List) Edit(id int, title string, prio Priority, minutes int) error {
	clean := strings.TrimSpace(title)
	if clean == "" {
		return ErrEmptyTitle
	}
	if minutes != 0 && (minutes < MinMinutes || minutes > MaxMinutes) {
		return ErrInvalidMinutes
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.tasks {
		if l.tasks[i].ID == id {
			l.tasks[i].Title = clean
			l.tasks[i].Priority = normalizePriority(prio)
			l.tasks[i].Minutes = minutes
			return nil
		}
	}
	return ErrNotFound
}

// Toggle flips the completion checkbox for task id.
func (l *List) Toggle(id int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.tasks {
		if l.tasks[i].ID == id {
			l.tasks[i].Done = !l.tasks[i].Done
			return true
		}
	}
	return false
}

// CyclePriority advances task id's priority (MED → HIGH → LOW → MED).
func (l *List) CyclePriority(id int) (Priority, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.tasks {
		if l.tasks[i].ID == id {
			l.tasks[i].Priority = l.tasks[i].Priority.Next()
			return l.tasks[i].Priority, true
		}
	}
	return PriorityMedium, false
}

// SetMinutes updates the attached timer duration (0 clears, 1–999 sets).
func (l *List) SetMinutes(id int, minutes int) error {
	if minutes != 0 && (minutes < MinMinutes || minutes > MaxMinutes) {
		return ErrInvalidMinutes
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.tasks {
		if l.tasks[i].ID == id {
			l.tasks[i].Minutes = minutes
			return nil
		}
	}
	return ErrNotFound
}

// Delete removes task id from the list.
func (l *List) Delete(id int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := range l.tasks {
		if l.tasks[i].ID == id {
			l.tasks = append(l.tasks[:i], l.tasks[i+1:]...)
			return true
		}
	}
	return false
}

// Find returns a copy of task id if it exists.
func (l *List) Find(id int) (Task, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, t := range l.tasks {
		if t.ID == id {
			return t, true
		}
	}
	return Task{}, false
}

// Counts returns total and completed task counts.
func (l *List) Counts() (total, done int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	total = len(l.tasks)
	for _, t := range l.tasks {
		if t.Done {
			done++
		}
	}
	return total, done
}

// SortMode returns the active sort order.
func (l *List) SortMode() SortMode {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.sortMode
}

// ToggleSort switches between SortPriority and SortCreated.
func (l *List) ToggleSort() SortMode {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.sortMode == SortPriority {
		l.sortMode = SortCreated
	} else {
		l.sortMode = SortPriority
	}
	return l.sortMode
}

// Items returns a sorted copy of all tasks according to the active SortMode.
func (l *List) Items() []Task {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Task, len(l.tasks))
	copy(out, l.tasks)

	if l.sortMode == SortCreated {
		sort.SliceStable(out, func(i, j int) bool {
			if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
				return out[i].CreatedAt.Before(out[j].CreatedAt)
			}
			return out[i].ID < out[j].ID
		})
		return out
	}

	// SortPriority: incomplete before completed, higher priority first, then oldest first.
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Done != out[j].Done {
			return !out[i].Done
		}
		if out[i].Priority != out[j].Priority {
			return out[i].Priority > out[j].Priority
		}
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

type storePayload struct {
	SortMode SortMode `json:"sort_mode"`
	Tasks    []Task   `json:"tasks"`
}

// Save writes the task list atomically to storePath. If storePath is empty,
// Save is a no-op returning nil.
func (l *List) Save() error {
	l.mu.Lock()
	path := l.storePath
	if path == "" {
		l.mu.Unlock()
		return nil
	}
	payload := storePayload{
		SortMode: l.sortMode,
		Tasks:    make([]Task, len(l.tasks)),
	}
	copy(payload.Tasks, l.tasks)
	l.mu.Unlock()

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".todos-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}

// Load reads tasks from storePath. Missing files or empty storePath return nil.
func (l *List) Load() error {
	l.mu.Lock()
	path := l.storePath
	l.mu.Unlock()
	if path == "" {
		return nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	var payload storePayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}

	maxID := 0
	for i := range payload.Tasks {
		payload.Tasks[i].Priority = normalizePriority(payload.Tasks[i].Priority)
		if payload.Tasks[i].ID > maxID {
			maxID = payload.Tasks[i].ID
		}
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	l.tasks = payload.Tasks
	if payload.SortMode == SortCreated || payload.SortMode == SortPriority {
		l.sortMode = payload.SortMode
	}
	l.nextID = maxID + 1
	return nil
}
