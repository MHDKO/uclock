package todo

import (
	"path/filepath"
	"testing"
	"time"
)

func TestCRUDAndPrioritySorting(t *testing.T) {
	now := time.Date(2026, 12, 28, 11, 0, 0, 0, time.UTC)
	clock := func() time.Time {
		cur := now
		now = now.Add(time.Minute)
		return cur
	}
	list := New(WithClock(clock))

	if _, err := list.Add("   ", PriorityHigh, 0); err != ErrEmptyTitle {
		t.Fatalf("expected ErrEmptyTitle, got %v", err)
	}
	if _, err := list.Add("Bad mins", PriorityLow, 1000); err != ErrInvalidMinutes {
		t.Fatalf("expected ErrInvalidMinutes, got %v", err)
	}

	tLow, err := list.Add("Clean desk", PriorityLow, 0)
	if err != nil {
		t.Fatal(err)
	}
	tMed, err := list.Add("Review notes", PriorityMedium, 25)
	if err != nil {
		t.Fatal(err)
	}
	tHigh, err := list.Add("Submit assignment", PriorityHigh, 45)
	if err != nil {
		t.Fatal(err)
	}

	items := list.Items()
	if items[0].ID != tHigh.ID || items[1].ID != tMed.ID || items[2].ID != tLow.ID {
		t.Fatalf("expected High > Med > Low order, got %+v", items)
	}

	// Mark High as done -> moves below incomplete tasks under SortPriority.
	if !list.Toggle(tHigh.ID) {
		t.Fatalf("Toggle failed")
	}
	items = list.Items()
	if items[0].ID != tMed.ID || items[1].ID != tLow.ID || items[2].ID != tHigh.ID {
		t.Fatalf("expected done task sorted last, got %+v", items)
	}

	// Toggle sort mode to ADDED -> original creation order.
	if mode := list.ToggleSort(); mode != SortCreated {
		t.Fatalf("expected SortCreated, got %v", mode)
	}
	items = list.Items()
	if items[0].ID != tLow.ID || items[1].ID != tMed.ID || items[2].ID != tHigh.ID {
		t.Fatalf("expected creation order, got %+v", items)
	}

	// Cycle priority MED -> HIGH -> LOW -> MED.
	if p, ok := list.CyclePriority(tMed.ID); !ok || p != PriorityHigh {
		t.Fatalf("expected MED->HIGH, got (%v, %v)", p, ok)
	}

	// Edit & set minutes.
	if err := list.Edit(tMed.ID, "Review final notes", PriorityHigh, 30); err != nil {
		t.Fatal(err)
	}
	if err := list.SetMinutes(tMed.ID, 0); err != nil {
		t.Fatal(err)
	}
	got, ok := list.Find(tMed.ID)
	if !ok || got.Title != "Review final notes" || got.Minutes != 0 {
		t.Fatalf("unexpected edited task: %+v", got)
	}

	total, done := list.Counts()
	if total != 3 || done != 1 {
		t.Fatalf("Counts() = (%d, %d), want (3, 1)", total, done)
	}

	if !list.Delete(tLow.ID) {
		t.Fatalf("Delete failed")
	}
	if list.Delete(tLow.ID) {
		t.Fatalf("second Delete should return false")
	}
}

func TestParseTaskMinutes(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int
	}{
		{"0", 0},
		{"1", 1},
		{" 25 ", 25},
		{"999", 999},
	} {
		got, err := ParseTaskMinutes(tc.raw)
		if err != nil || got != tc.want {
			t.Errorf("ParseTaskMinutes(%q) = (%d, %v), want (%d, nil)", tc.raw, got, err, tc.want)
		}
	}
	for _, bad := range []string{"", "-5", "1000", "abc", "12.5"} {
		if _, err := ParseTaskMinutes(bad); err == nil {
			t.Errorf("ParseTaskMinutes(%q) expected error", bad)
		}
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "uclock", "todos.json")
	l1 := New(WithStorePath(path))
	_, _ = l1.Add("First", PriorityHigh, 20)
	t2, _ := l1.Add("Second", PriorityLow, 0)
	l1.Toggle(t2.ID)
	l1.ToggleSort()
	if err := l1.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	l2 := New(WithStorePath(path))
	if err := l2.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if l2.SortMode() != SortCreated {
		t.Fatalf("expected restored SortCreated, got %v", l2.SortMode())
	}
	total, done := l2.Counts()
	if total != 2 || done != 1 {
		t.Fatalf("restored counts = (%d, %d), want (2, 1)", total, done)
	}
	// Adding a new task should get ID > 2.
	t3, err := l2.Add("Third", PriorityMedium, 10)
	if err != nil || t3.ID != 3 {
		t.Fatalf("expected next ID 3, got %+v err=%v", t3, err)
	}
}
