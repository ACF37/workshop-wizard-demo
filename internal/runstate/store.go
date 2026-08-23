package runstate

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"

	"workshop-wizard-demo/internal/wizard"
)

var (
	ErrNotFound    = errors.New("run not found")
	ErrInvalidPage = errors.New("invalid current page")
	ErrUnknownTask = errors.New("unknown task")
)

// Course is the data accumulated while a participant follows the wizard.
type Course struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Target      string `json:"target"`
	Goal        string `json:"goal"`
	Datetime    string `json:"datetime"`
	Location    string `json:"location"`
}

// Run is one participant's in-memory wizard session.
type Run struct {
	ID          string          `json:"id"`
	Course      Course          `json:"course"`
	Tasks       map[string]bool `json:"tasks"`
	CurrentPage int             `json:"currentPage"`
	Completed   bool            `json:"completed"`
}

// CoursePatch distinguishes an omitted field from an explicitly empty value.
type CoursePatch struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Target      *string `json:"target,omitempty"`
	Goal        *string `json:"goal,omitempty"`
	Datetime    *string `json:"datetime,omitempty"`
	Location    *string `json:"location,omitempty"`
}

// Patch contains the independently optional changes accepted for a Run.
type Patch struct {
	Course      *CoursePatch    `json:"course,omitempty"`
	Tasks       map[string]bool `json:"tasks,omitempty"`
	CurrentPage *int            `json:"currentPage,omitempty"`
	Completed   *bool           `json:"completed,omitempty"`
}

// Store keeps independent demo sessions in memory. Its contents intentionally
// disappear when the process exits.
type Store struct {
	mu           sync.RWMutex
	runs         map[string]Run
	taskDefaults map[string]bool
	pageCount    int
}

// NewStore derives valid task IDs and their initial values from the document.
func NewStore(document wizard.Document) *Store {
	taskDefaults := make(map[string]bool)
	for _, page := range document.Pages {
		for _, node := range page.Nodes {
			if node.Type == "task" && node.TaskID != "" {
				taskDefaults[node.TaskID] = node.CheckedByDefault
			}
		}
	}

	return &Store{
		runs:         make(map[string]Run),
		taskDefaults: taskDefaults,
		pageCount:    len(document.Pages),
	}
}

// Create starts a new run with the document's task defaults.
func (s *Store) Create() (Run, error) {
	for {
		id, err := randomID()
		if err != nil {
			return Run{}, fmt.Errorf("generate run ID: %w", err)
		}

		s.mu.Lock()
		if _, exists := s.runs[id]; exists {
			s.mu.Unlock()
			continue
		}

		run := Run{
			ID:          id,
			Tasks:       cloneTasks(s.taskDefaults),
			CurrentPage: 0,
		}
		s.runs[id] = run
		created := cloneRun(run)
		s.mu.Unlock()
		return created, nil
	}
}

// Get returns an isolated copy of a run.
func (s *Store) Get(id string) (Run, error) {
	s.mu.RLock()
	run, ok := s.runs[id]
	if ok {
		run = cloneRun(run)
	}
	s.mu.RUnlock()
	if !ok {
		return Run{}, ErrNotFound
	}
	return run, nil
}

// Patch validates and applies all supplied changes atomically.
func (s *Store) Patch(id string, patch Patch) (Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	run, ok := s.runs[id]
	if !ok {
		return Run{}, ErrNotFound
	}

	if patch.CurrentPage != nil && (*patch.CurrentPage < 0 || *patch.CurrentPage >= s.pageCount) {
		return Run{}, fmt.Errorf("%w: %d", ErrInvalidPage, *patch.CurrentPage)
	}
	for taskID := range patch.Tasks {
		if _, ok := s.taskDefaults[taskID]; !ok {
			return Run{}, fmt.Errorf("%w: %s", ErrUnknownTask, taskID)
		}
	}

	if patch.Course != nil {
		applyCoursePatch(&run.Course, *patch.Course)
	}
	for taskID, checked := range patch.Tasks {
		run.Tasks[taskID] = checked
	}
	if patch.CurrentPage != nil {
		run.CurrentPage = *patch.CurrentPage
	}
	if patch.Completed != nil {
		run.Completed = *patch.Completed
	}

	s.runs[id] = run
	return cloneRun(run), nil
}

func applyCoursePatch(course *Course, patch CoursePatch) {
	if patch.Name != nil {
		course.Name = *patch.Name
	}
	if patch.Description != nil {
		course.Description = *patch.Description
	}
	if patch.Target != nil {
		course.Target = *patch.Target
	}
	if patch.Goal != nil {
		course.Goal = *patch.Goal
	}
	if patch.Datetime != nil {
		course.Datetime = *patch.Datetime
	}
	if patch.Location != nil {
		course.Location = *patch.Location
	}
}

func randomID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}

func cloneRun(run Run) Run {
	run.Tasks = cloneTasks(run.Tasks)
	return run
}

func cloneTasks(tasks map[string]bool) map[string]bool {
	cloned := make(map[string]bool, len(tasks))
	for id, checked := range tasks {
		cloned[id] = checked
	}
	return cloned
}
