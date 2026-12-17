package main

import "testing"

func TestGreeting(t *testing.T) {
	if got, want := greeting("Ada"), "Hello, Ada!"; got != want {
		t.Errorf("greeting = %q, want %q", got, want)
	}
}
