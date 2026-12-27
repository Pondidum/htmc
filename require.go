package main

import "testing"

func requireEqual(t *testing.T, expected any, actual any) {
	if expected != actual {
		t.Logf("expected: %v\n", expected)
		t.Logf("actual:   %v\n", actual)
		t.FailNow()
	}
}

func requireNoError(t *testing.T, err error) {
	if err != nil {
		t.Logf("expected no error, but got: %v", err)
		t.FailNow()
	}
}
