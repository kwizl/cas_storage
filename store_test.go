package main

import (
	"bytes"
	"fmt"
	"io"
	"testing"
)

func TestPathTransformFunc(t *testing.T) {
	key := "bestpicture"
	pathKey := CASPathTransformFunc(key)
	expectedOriginalKey := "71056ad8aa24742ea41ea36fa2e3452a31636e82"
	expectedPathName := "71056/ad8aa/24742/ea41e/a36fa/2e345/2a316/36e82"

	if pathKey.PathName != expectedPathName {
		t.Errorf("Expected path name %s, but got %s", expectedPathName, pathKey.PathName)
	}

	if pathKey.Filename != expectedOriginalKey {
		t.Errorf("Expected original key %s, but got %s", expectedOriginalKey, pathKey.Filename)
	}

	fmt.Println(pathKey)
}

func TestStoreDeleteKey(t *testing.T) {
	opts := StoreOpts{
		PathTransformFunc: CASPathTransformFunc,
	}

	s := NewStore(opts)
	key := "mumsspecials"
	data := []byte("some jpg bytes")
	if err := s.writeStream(key, bytes.NewBuffer(data)); err != nil {
		t.Error(err)
	}

	if err := s.Delete(key); err != nil {
		t.Error(err)
	}
}

func TestStore(t *testing.T) {
	opts := StoreOpts{
		PathTransformFunc: CASPathTransformFunc,
	}

	s := NewStore(opts)

	key := "mumsspecials"
	data := []byte("some jpg bytes")
	if err := s.writeStream(key, bytes.NewBuffer(data)); err != nil {
		t.Error(err)
	}

	r, err := s.Read(key)
	if err != nil {
		t.Error(err)
	}

	b, _ := io.ReadAll(r)

	fmt.Printf("Data is %s", string(b))

	if string(b) != string(data) {
		t.Errorf("Want %s have %s", data, b)
	}
}
