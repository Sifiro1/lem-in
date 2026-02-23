package main

import (
	"reflect"
	"testing"
)

func TestBFS_Simple(t *testing.T) {
	g := Graph{
		"0": {"2"},
		"2": {"3"},
		"3": {"1"},
		"1": {},
	}
	path := g.BFS("0", "1")
	want := []string{"0", "2", "3", "1"}
	if !reflect.DeepEqual(path, want) {
		t.Errorf("BFS = %v, want %v", path, want)
	}
}

func TestBFS_NoPath(t *testing.T) {
	g := Graph{
		"a": {"b"},
		"b": {},
		"c": {},
	}
	path := g.BFS("a", "c")
	if path != nil {
		t.Errorf("BFS expected nil, got %v", path)
	}
}

func TestFindDisjointPaths_EdgeDisjoint(t *testing.T) {
	g := Graph{
		"0": {"1", "3"},
		"1": {"2"},
		"2": {"3"},
		"3": {},
	}
	paths := g.FindDisjointPaths("0", "3", 5)
	if len(paths) != 2 {
		t.Errorf("expected 2 edge-disjoint paths, got %d", len(paths))
	}
	// First path shortest: 0-3
	if len(paths[0]) != 2 {
		t.Errorf("first path length = %d, want 2", len(paths[0]))
	}
	// Second path: 0-1-2-3
	if len(paths[1]) != 4 {
		t.Errorf("second path length = %d, want 4", len(paths[1]))
	}
}

func TestRemoveEdge(t *testing.T) {
	g := Graph{
		"a": {"b", "c"},
		"b": {"a"},
		"c": {"a"},
	}
	g.RemoveEdge("a", "b")
	if len(g["a"]) != 1 || g["a"][0] != "c" {
		t.Errorf("after RemoveEdge(a,b): g[a] = %v", g["a"])
	}
	if len(g["b"]) != 0 {
		t.Errorf("after RemoveEdge(a,b): g[b] = %v", g["b"])
	}
}
