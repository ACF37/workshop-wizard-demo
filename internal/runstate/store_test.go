package runstate

import (
	"errors"
	"sync"
	"testing"

	"workshop-wizard-demo/internal/wizard"
)

func TestStoreCreateUsesDocumentTaskDefaults(t *testing.T) {
	store := NewStore(testDocument())

	first, err := store.Create()
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	second, err := store.Create()
	if err != nil {
		t.Fatalf("Create() second error = %v", err)
	}

	if first.ID == "" || second.ID == "" {
		t.Fatal("Create() returned an empty ID")
	}
	if first.ID == second.ID {
		t.Fatalf("Create() returned duplicate IDs: %q", first.ID)
	}
	if len(first.ID) != 32 {
		t.Fatalf("Create() ID length = %d, want 32", len(first.ID))
	}
	if got, want := first.Tasks["prepare-room"], false; got != want {
		t.Fatalf("prepare-room default = %v, want %v", got, want)
	}
	if got, want := first.Tasks["confirm-copy"], true; got != want {
		t.Fatalf("confirm-copy default = %v, want %v", got, want)
	}

	first.Tasks["prepare-room"] = true
	stored, err := store.Get(first.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if stored.Tasks["prepare-room"] {
		t.Fatal("mutating the Create() result changed the stored task map")
	}
}

func TestStoreGetReturnsClone(t *testing.T) {
	store := NewStore(testDocument())
	run, err := store.Create()
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := store.Get(run.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	got.Tasks["prepare-room"] = true

	again, err := store.Get(run.ID)
	if err != nil {
		t.Fatalf("Get() second error = %v", err)
	}
	if again.Tasks["prepare-room"] {
		t.Fatal("mutating a Get() result changed the stored task map")
	}

	if _, err := store.Get("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get(missing) error = %v, want ErrNotFound", err)
	}
}

func TestStorePatchAppliesPartialUpdate(t *testing.T) {
	store := NewStore(testDocument())
	run, err := store.Create()
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	name := "Go入門講習会"
	empty := ""
	page := 1
	completed := true
	updated, err := store.Patch(run.ID, Patch{
		Course: &CoursePatch{
			Name:        &name,
			Description: &empty,
		},
		Tasks:       map[string]bool{"prepare-room": true},
		CurrentPage: &page,
		Completed:   &completed,
	})
	if err != nil {
		t.Fatalf("Patch() error = %v", err)
	}

	if updated.Course.Name != name {
		t.Fatalf("Course.Name = %q, want %q", updated.Course.Name, name)
	}
	if updated.Course.Description != "" {
		t.Fatalf("Course.Description = %q, want explicitly empty", updated.Course.Description)
	}
	if !updated.Tasks["prepare-room"] || updated.CurrentPage != page || !updated.Completed {
		t.Fatalf("Patch() result = %#v", updated)
	}

	updated.Tasks["prepare-room"] = false
	stored, err := store.Get(run.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !stored.Tasks["prepare-room"] {
		t.Fatal("mutating the Patch() result changed the stored task map")
	}
}

func TestStorePatchRejectsInvalidChangesAtomically(t *testing.T) {
	store := NewStore(testDocument())
	run, err := store.Create()
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	name := "should not be stored"
	invalidPage := 2
	if _, err := store.Patch(run.ID, Patch{
		Course:      &CoursePatch{Name: &name},
		CurrentPage: &invalidPage,
	}); !errors.Is(err, ErrInvalidPage) {
		t.Fatalf("Patch(invalid page) error = %v, want ErrInvalidPage", err)
	}

	if _, err := store.Patch(run.ID, Patch{
		Course: &CoursePatch{Name: &name},
		Tasks:  map[string]bool{"not-in-document": true},
	}); !errors.Is(err, ErrUnknownTask) {
		t.Fatalf("Patch(unknown task) error = %v, want ErrUnknownTask", err)
	}

	stored, err := store.Get(run.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if stored.Course.Name != "" {
		t.Fatalf("invalid patch partially changed Course.Name to %q", stored.Course.Name)
	}

	if _, err := store.Patch("missing", Patch{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Patch(missing) error = %v, want ErrNotFound", err)
	}
}

func TestStoreConcurrentGetAndPatch(t *testing.T) {
	store := NewStore(testDocument())
	run, err := store.Create()
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(checked bool) {
			defer wg.Done()
			if _, err := store.Patch(run.ID, Patch{
				Tasks: map[string]bool{"prepare-room": checked},
			}); err != nil {
				t.Errorf("Patch() error = %v", err)
			}
			got, err := store.Get(run.ID)
			if err != nil {
				t.Errorf("Get() error = %v", err)
				return
			}
			got.Tasks["prepare-room"] = !checked
		}(i%2 == 0)
	}
	wg.Wait()

	if _, err := store.Get(run.ID); err != nil {
		t.Fatalf("Get() after concurrent access error = %v", err)
	}
}

func testDocument() wizard.Document {
	return wizard.Document{
		Pages: []wizard.Page{
			{
				Nodes: []wizard.Node{
					{Type: "task", TaskID: "prepare-room", CheckedByDefault: false},
				},
			},
			{
				Nodes: []wizard.Node{
					{Type: "task", TaskID: "confirm-copy", CheckedByDefault: true},
				},
			},
		},
	}
}
