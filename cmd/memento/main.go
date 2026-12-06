package main

import "fmt"

// Memento
type Snapshot struct {
	content string
}

// Originator
type Editor struct {
	content string
}

func (e *Editor) Write(text string) {
	e.content += text
}
func (e *Editor) CreateSnapshot() Snapshot {
	return Snapshot{content: e.content}
}
func (e *Editor) Restore(snapshot *Snapshot) {
	e.content = snapshot.content
}

// Caretaker
type SnapshotHistory struct {
	history []Snapshot
}

func (h *SnapshotHistory) Push(snapshot Snapshot) {
	h.history = append(h.history, snapshot)
}
func (h *SnapshotHistory) Pop() (Snapshot, bool) {
	if len(h.history) == 0 {
		return Snapshot{}, false
	}

	lastIndex := len(h.history) - 1
	lastElem := h.history[lastIndex]
	h.history = h.history[:lastIndex]

	return lastElem, true
}
func (h *SnapshotHistory) HasSnapshots() bool {
	return len(h.history) > 0
}

func main() {
	editor := Editor{}
	history := SnapshotHistory{}

	history.Push(editor.CreateSnapshot())

	editor.Write("Hello")
	history.Push(editor.CreateSnapshot())

	editor.Write(", World!")
	history.Push(editor.CreateSnapshot())

	for history.HasSnapshots() {
		s, _ := history.Pop()
		editor.Restore(&s)
		fmt.Printf("content=\"%s\"\n", editor.content)
	}
}
