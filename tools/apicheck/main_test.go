package main

import (
	"bytes"
	"golang.org/x/exp/apidiff"
	"testing"
)

func TestRemovedMethod(t *testing.T) {
	a, b := load("testdata/old"), load("testdata/new")
	var buf bytes.Buffer
	r := apidiff.Changes(a["example.org/sdk"], b["example.org/sdk"])
	if err := r.TextIncompatible(&buf, false); err != nil || !bytes.Contains(buf.Bytes(), []byte("Send")) {
		t.Fatal(err, buf.String())
	}
}
