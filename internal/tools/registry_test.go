package tools

import (
	"context"
	"testing"
)

func TestRegistry_RegisterGetList(t *testing.T) {
	root := t.TempDir()
	r := NewRegistry()
	r.Register(NewReadFileTool(root, 1000))
	r.Register(NewWriteFileTool(root))
	r.Register(NewFinishTool())

	if _, ok := r.Get("write_file"); !ok {
		t.Error("Get(\"write_file\"): want found")
	}
	if _, ok := r.Get("does_not_exist"); ok {
		t.Error("Get(\"does_not_exist\"): want not found")
	}

	names := make([]string, 0)
	for _, tool := range r.List() {
		names = append(names, tool.Name())
	}
	want := []string{"finish", "read_file", "write_file"}
	if len(names) != len(want) {
		t.Fatalf("List() returned %v, want %v", names, want)
	}
	for i, n := range want {
		if names[i] != n {
			t.Errorf("List()[%d] = %q, want %q (want sorted order)", i, names[i], n)
		}
	}
}

func TestRegistry_DuplicateRegistrationPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Register: want panic on duplicate tool name")
		}
	}()
	r := NewRegistry()
	r.Register(NewFinishTool())
	r.Register(NewFinishTool())
}

func TestRegistry_DispatchByName(t *testing.T) {
	root := t.TempDir()
	r := NewRegistry()
	r.Register(NewWriteFileTool(root))

	tool, ok := r.Get("write_file")
	if !ok {
		t.Fatal("Get(\"write_file\"): want found")
	}
	res, err := tool.Execute(context.Background(), map[string]any{"path": "out.txt", "content": "hi"})
	if err != nil {
		t.Fatalf("Execute: unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("Execute: unexpected IsError result: %s", res.Content)
	}
}
