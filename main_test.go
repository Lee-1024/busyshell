package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPlayback(t *testing.T) {
	var m terminal
	m.init()
	seen := map[string]bool{}
	for range 140 {
		s := m.script()
		if !strings.HasPrefix(s, "$ ") {
			t.Fatal(s)
		}
		seen[s] = true
	}
	for _, b := range []bag{m.code, m.ops, m.commands, m.chats} {
		for _, s := range b.items {
			if !seen[s] {
				t.Fatal(s)
			}
		}
	}
	t.Log(len(m.code.items), len(m.ops.items), len(m.commands.items), len(m.streams.items))
	for range 100000 {
		m.step()
		if !utf8.ValidString(m.history[len(m.history)-1].s) {
			t.Fatal("invalid UTF-8 frame")
		}
		if len(m.history) > 180 {
			t.Fatal("unbounded history")
		}
	}
}
