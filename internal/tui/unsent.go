package tui

import (
	"fmt"
	"strings"
)

// unsentMessage is composer content that has not reached Slack: text the user typed, files they
// staged, or a send that failed. It is always kept under the conversation it was written for,
// and is only ever put back into the composer while that conversation is open.
type unsentMessage struct {
	text       string
	editTS     string // set when text is an edit of an existing message
	files      []string
	wireMap    map[string]string
	wireCounts map[string]int
}

func conversationKey(teamID, channelID, threadTS string) string {
	return teamID + "/" + channelID + "/" + threadTS
}

// activeKey identifies the conversation the composer currently sends to.
func (m *Model) activeKey() string {
	if m.activeChan == nil {
		return ""
	}
	tts := ""
	if m.threadOpen {
		tts = m.threadTS
	}
	return conversationKey(m.activeChan.TeamID, m.activeChan.ID, tts)
}

// composerHasUnsentText reports whether the composer holds something other than the draft that
// was loaded into it.
func (m *Model) composerHasUnsentText() bool {
	v := m.composer.Value()
	return strings.TrimSpace(v) != "" && v != m.composerLoaded
}

// setComposerDraft fills the composer with a saved draft (or empties it).
func (m *Model) setComposerDraft(text string) {
	m.composer.SetValue(text)
	m.composerLoaded = text
}

// takeComposer removes and returns the composer's content.
func (m *Model) takeComposer() unsentMessage {
	u := unsentMessage{
		text:       m.composer.Value(),
		editTS:     m.editingTS,
		files:      m.pendingFiles,
		wireMap:    m.composerWireMap,
		wireCounts: m.composerWireCounts,
	}
	m.setComposerDraft("")
	m.editingTS = ""
	m.pendingFiles = nil
	m.composerWireMap = make(map[string]string)
	m.composerWireCounts = make(map[string]int)
	m.clearComposerAutocomplete()
	return u
}

// stashComposer sets aside unsent text and files before the composer is used for something else.
func (m *Model) stashComposer() {
	if m.activeChan == nil || m.triageMode {
		return
	}
	key := m.activeKey()
	keepText := m.composerHasUnsentText() && m.editingTS == ""
	u := m.takeComposer()
	if !keepText {
		u.text = ""
	}
	u.editTS = ""
	m.keepUnsent(key, u)
}

// keepUnsent stores u for a conversation, to be restored when the user is next there.
func (m *Model) keepUnsent(key string, u unsentMessage) {
	if strings.TrimSpace(u.text) == "" && len(u.files) == 0 {
		return
	}
	cur, ok := m.unsent[key]
	if ok {
		u.files = append(append([]string(nil), cur.files...), u.files...)
		switch {
		case strings.TrimSpace(u.text) == "" || (u.editTS != "" && cur.text != ""):
			u.text, u.editTS, u.wireMap, u.wireCounts = cur.text, cur.editTS, cur.wireMap, cur.wireCounts
		case cur.text != "" && cur.editTS == "":
			u.text = cur.text + "\n" + u.text
			wires, counts := make(map[string]string), make(map[string]int)
			for _, part := range []unsentMessage{cur, u} {
				for k, v := range part.wireMap {
					wires[k] = v
				}
				for k, n := range part.wireCounts {
					counts[k] += n
				}
			}
			u.wireMap, u.wireCounts = wires, counts
		}
	}
	m.unsent[key] = u
}

// restoreUnsent puts back content kept for the open conversation. The composer must be free.
func (m *Model) restoreUnsent() bool {
	key := m.activeKey()
	u, ok := m.unsent[key]
	if !ok {
		return false
	}
	delete(m.unsent, key)
	m.pendingFiles = append(m.pendingFiles, u.files...)
	if u.text == "" {
		return false
	}
	m.composer.SetValue(u.text)
	m.composerLoaded = ""
	m.editingTS = u.editTS
	if u.wireMap != nil {
		m.composerWireMap = u.wireMap
	}
	if u.wireCounts != nil {
		m.composerWireCounts = u.wireCounts
	}
	return true
}

// handleFailedSend returns undelivered content to its own conversation, never to whichever one
// happens to be open now, and returns the error text to show.
func (m *Model) handleFailedSend(f failedSend, err error) string {
	composerFree := !m.composerHasUnsentText()
	m.keepUnsent(f.key, f.content)
	if !m.triageMode && f.key == m.activeKey() && composerFree && m.editingTS == "" && len(m.pendingFiles) == 0 {
		m.restoreUnsent()
		m.setFocus(focusComposer)
		return "Send failed (message restored): " + err.Error()
	}
	return fmt.Sprintf("Sending to %s failed (message kept there): %s", f.label, err.Error())
}

// failedSend is what to give back to the user if a send does not go through.
type failedSend struct {
	key     string // conversationKey of the destination
	label   string
	content unsentMessage
}

// attachFiles stages files for the conversation they were attached in.
func (m *Model) attachFiles(key string, files ...string) bool {
	if m.triageMode || key != m.activeKey() {
		m.keepUnsent(key, unsentMessage{files: files})
		return false
	}
	m.pendingFiles = append(m.pendingFiles, files...)
	m.setFocus(focusComposer)
	return true
}
