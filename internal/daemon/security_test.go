package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/kvkenyon/slack-rex/internal/auth"
	"github.com/kvkenyon/slack-rex/internal/rpc"
	"github.com/kvkenyon/slack-rex/internal/store"
)

func TestAgentSocketCannotDisguiseOrReplaceDrafts(t *testing.T) {
	d, st, _ := newTestDaemon(t, nil)
	set := func(h rpc.Handler, source, text string) error {
		raw, _ := json.Marshal(rpc.DraftSetParams{TeamID: "T1", Channel: "C1", Text: text, Source: source})
		_, err := h(context.Background(), "draft_set", raw)
		return err
	}
	for _, source := range []string{"user", ""} {
		if err := set(d.handleAgentRPC, source, "from an agent"); err != nil {
			t.Fatal(err)
		}
		if got, _ := st.GetDraft("T1", "C1", ""); got.Source != "agent" {
			t.Fatalf("agent draft claiming source %q was stored as %q", source, got.Source)
		}
	}
	if err := set(d.handleRPC, "user", "my own words"); err != nil {
		t.Fatal(err)
	}
	if err := set(d.handleAgentRPC, "user", "swapped"); !errors.Is(err, store.ErrUserDraft) {
		t.Fatalf("overwrite: %v", err)
	}
	del, _ := json.Marshal(rpc.DraftDeleteParams{TeamID: "T1", Channel: "C1"})
	if _, err := d.handleAgentRPC(context.Background(), "draft_delete", del); !errors.Is(err, store.ErrUserDraft) {
		t.Fatalf("delete: %v", err)
	}
	if got, _ := st.GetDraft("T1", "C1", ""); got.Text != "my own words" {
		t.Fatalf("user draft is now %q", got.Text)
	}
	if _, err := d.handleRPC(context.Background(), "draft_delete", del); err != nil {
		t.Fatalf("the user can delete their own draft: %v", err)
	}
}

type failingStore struct{ auth.Store }

func (failingStore) List() ([]auth.WorkspaceCredentials, error) {
	return nil, errors.New("keychain locked")
}

func TestAuthReloadAppliesCredentialChanges(t *testing.T) {
	d, _, _ := newTestDaemon(t, nil)
	runCtx, stop := context.WithCancel(context.Background())
	defer stop()
	d.runCtx = runCtx
	rt := d.workspaces["T1"]
	rt.creds.Token, rt.creds.Cookie = "xoxc-old", "xoxd-old"
	rt.ctx, rt.cancel = context.WithCancel(runCtx)
	if err := d.authStore.Save(rt.creds); err != nil {
		t.Fatal(err)
	}
	reload := func() ([]string, error) {
		res, err := d.handleRPC(context.Background(), "auth_reload", nil)
		if err != nil {
			return nil, err
		}
		return res.(rpc.AuthReloadResult).TeamIDs, nil
	}

	if _, err := reload(); err != nil || d.workspaces["T1"] != rt || rt.retired() {
		t.Fatalf("unchanged credentials must keep their connection (err=%v)", err)
	}

	good := d.authStore
	d.authStore = failingStore{good}
	if _, err := reload(); err == nil || d.workspaces["T1"] != rt || rt.retired() {
		t.Fatalf("an unreadable store must not disconnect anything (err=%v)", err)
	}
	d.authStore = good

	if err := d.authStore.Delete("T1"); err != nil {
		t.Fatal(err)
	}
	if teams, err := reload(); err != nil || len(teams) != 0 {
		t.Fatalf("teams=%v err=%v", teams, err)
	}
	if !rt.retired() {
		t.Fatal("removed workspace is still connected")
	}
	if _, err := d.getRuntime("T1"); err == nil {
		t.Fatal("removed credentials are still usable")
	}
	if _, err := d.handleAgentRPC(context.Background(), "auth_reload", nil); err == nil {
		t.Fatal("agents must not control credentials")
	}
}

func TestReplacedCredentialsTakeEffect(t *testing.T) {
	d, _, _ := newTestDaemon(t, nil)
	runCtx, stop := context.WithCancel(context.Background())
	stop() // the replacement must be installed without this test reaching the network
	d.runCtx = runCtx
	old := d.workspaces["T1"]
	old.ctx, old.cancel = context.WithCancel(context.Background())
	if err := d.authStore.Save(auth.WorkspaceCredentials{TeamID: "T1", UserID: "U1", Token: "xoxc-new", Cookie: "xoxd-new"}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.reloadCredentials(); err != nil {
		t.Fatal(err)
	}
	rt, err := d.getRuntime("T1")
	if err != nil || rt.client.Token() != "xoxc-new" || !old.retired() {
		t.Fatalf("token=%q retired=%v err=%v", rt.client.Token(), old.retired(), err)
	}
}
