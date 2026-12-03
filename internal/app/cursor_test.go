package app

import (
	"testing"
	"time"
)

func TestCursorRoundTrip(t *testing.T) {
	in := Cursor{
		CreatedAt: time.Date(2026, 3, 15, 12, 30, 0, 0, time.UTC),
		ID:        42,
	}
	tok, err := encodeCursor(in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := decodeCursor(tok)
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != in.ID || !out.CreatedAt.Equal(in.CreatedAt) {
		t.Fatalf("got %+v want %+v", out, in)
	}
}

func TestDecodeCursorEmpty(t *testing.T) {
	c, err := decodeCursor("")
	if err != nil || c != nil {
		t.Fatalf("got (%v, %v)", c, err)
	}
}
