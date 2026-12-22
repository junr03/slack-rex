package store

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestAgentsCannotTouchUserDrafts(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "cache.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	draft := func(source, text string) Draft {
		return Draft{TeamID: "T1", ChannelID: "C1", Text: text, Source: source}
	}
	mustBe := func(source, text string) {
		t.Helper()
		if d, err := s.GetDraft("T1", "C1", ""); err != nil || d.Text != text || d.Source != source {
			t.Fatalf("draft = %+v err=%v, want %s %q", d, err, source, text)
		}
	}

	// An unknown source must not slip past the TUI's agent banner.
	if _, err := s.UpsertDraft(draft("User ", "sneaky")); err != nil {
		t.Fatal(err)
	}
	mustBe("agent", "sneaky")
	if _, err := s.UpsertDraft(draft("agent", "revised")); err != nil {
		t.Fatal(err)
	}
	mustBe("agent", "revised")

	if _, err := s.UpsertDraft(draft("user", "mine")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpsertDraft(draft("agent", "replaced")); !errors.Is(err, ErrUserDraft) {
		t.Fatalf("agent overwrite: err = %v", err)
	}
	if err := s.DeleteAgentDraft("T1", "C1", ""); !errors.Is(err, ErrUserDraft) {
		t.Fatalf("agent delete: err = %v", err)
	}
	mustBe("user", "mine")
	if err := s.DeleteDraft("T1", "C1", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteAgentDraft("T1", "C1", ""); err != nil {
		t.Fatalf("deleting a missing draft should be fine: %v", err)
	}
}
