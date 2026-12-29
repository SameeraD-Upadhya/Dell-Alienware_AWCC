package ipc

import (
	"bytes"
	"strings"
	"testing"
)

func TestProtocolRoundTripAndSizeLimit(t *testing.T) {
	var buf bytes.Buffer
	want := Request{Cmd: "mode", Arg: "balanced"}
	if err := WriteJSON(&buf, want); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	var got Request
	if err := ReadJSON(&buf, &got); err != nil {
		t.Fatalf("ReadJSON: %v", err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	oversized := Request{Cmd: "mode", Arg: strings.Repeat("a", MaxLineBytes)}
	if err := WriteJSON(&bytes.Buffer{}, oversized); err == nil {
		t.Fatal("expected error for oversized WriteJSON")
	}
	if err := ReadJSON(strings.NewReader(strings.Repeat("x", MaxLineBytes+10)), &got); err == nil {
		t.Fatal("expected error for oversized ReadJSON")
	}
}
