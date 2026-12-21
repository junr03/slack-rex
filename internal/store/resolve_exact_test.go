package store

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveChannelExactNeverGuesses(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "cache.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_ = s.UpsertWorkspace(Workspace{TeamID: "T1", Name: "One"})
	_ = s.UpsertWorkspace(Workspace{TeamID: "T2", Name: "Two"})
	_ = s.UpsertUsers([]User{
		{TeamID: "T1", ID: "U1", Name: "alice", DisplayName: "Alice Chen"},
		{TeamID: "T1", ID: "U2", Name: "sam1", DisplayName: "Sam"},
		{TeamID: "T1", ID: "U3", Name: "sam2", DisplayName: "Sam"},
	})
	if err := s.UpsertChannels([]Channel{
		{TeamID: "T1", ID: "C1", Name: "eng-leads", Kind: "private"},
		{TeamID: "T1", ID: "C2", Name: "general", Kind: "channel"},
		{TeamID: "T2", ID: "C3", Name: "general", Kind: "channel"},
		{TeamID: "T1", ID: "C4", Name: "alice", Kind: "channel"},
		{TeamID: "T1", ID: "C5", Name: "shared", Kind: "channel"},
		{TeamID: "T2", ID: "C5", Name: "shared-ext", Kind: "channel"},
		{TeamID: "T1", ID: "D1", Kind: "dm", DMUserID: "U1"},
		{TeamID: "T1", ID: "D2", Kind: "dm", DMUserID: "U2"},
		{TeamID: "T1", ID: "D3", Kind: "dm", DMUserID: "U3"},
	}); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct{ team, query, want, wantErr string }{
		{"", "#eng-leads", "T1/C1", ""},
		{"", "ENG-LEADS", "T1/C1", ""},
		{"", "C1", "T1/C1", ""},
		{"T2", "#general", "T2/C3", ""},
		{"T2", "C5", "T2/C5", ""},
		{"", "@alice", "T1/D1", ""}, // by handle, and never the #alice channel
		{"", "@Alice Chen", "T1/D1", ""},
		{"", "#alice", "T1/C4", ""},
		{"", "@sam1", "T1/D2", ""},

		{"", "#eng", "", "did you mean: #eng-leads"},
		{"", "#general", "", "ambiguous"},
		{"", "C5", "", "ambiguous"},
		{"", "alice", "", "ambiguous"},
		{"", "@Sam", "", "ambiguous"},
		{"", "#nope", "", "not found"},
		{"", "#", "", "required"},
		{"", " ", "", "required"},
	} {
		ch, err := s.ResolveChannelExact(tt.team, tt.query)
		if tt.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("%q: got %s/%s err=%v, want error containing %q", tt.query, ch.TeamID, ch.ID, err, tt.wantErr)
			}
			continue
		}
		if got := ch.TeamID + "/" + ch.ID; err != nil || got != tt.want {
			t.Errorf("%q: got %s err=%v, want %s", tt.query, got, err, tt.want)
		}
	}
}
