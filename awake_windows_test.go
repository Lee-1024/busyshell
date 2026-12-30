package main

import "testing"

func TestKeepAwake(t *testing.T) {
	ok, release := keepAwake()
	defer release()
	if !ok {
		t.Fatal("Windows rejected execution state")
	}
	flags := uintptr(continuous | displayRequired | systemRequired)
	prev, _, _ := executionState.Call(flags)
	if prev&flags != flags {
		t.Fatalf("unexpected state %x", prev)
	}
}
