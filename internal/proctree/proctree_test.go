package proctree

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

const statusFixture = "Name:\tnamed\nState:\tS (sleeping)\nPPid:\t1\nVmRSS:\t 1024 kB\n"

func TestParseStatus(t *testing.T) {
	proc, err := ParseStatus(strings.NewReader(statusFixture))
	if err != nil {
		t.Fatalf("parse status: %v", err)
	}
	if proc.Name != "named" || proc.PPID != 1 || proc.State != "S (sleeping)" {
		t.Fatalf("unexpected proc: %+v", proc)
	}
}

func TestParseStatusRejectsMissingName(t *testing.T) {
	if _, err := ParseStatus(strings.NewReader("State:\tR\n")); err == nil {
		t.Fatal("expected error for status without a Name field")
	}
}

func fixtureProcs() []Proc {
	return []Proc{
		{PID: 1, PPID: 0, Name: "systemd", State: "S"},
		{PID: 42, PPID: 1, Name: "named", State: "S"},
		{PID: 43, PPID: 1, Name: "dnsmasq", State: "S"},
		{PID: 77, PPID: 42, Name: "named-worker", State: "R"},
		{PID: 78, PPID: 77, Name: "named-helper", State: "S"},
	}
}

func TestBuildTreeLinksChildren(t *testing.T) {
	tree, err := BuildTree(fixtureProcs(), 1)
	if err != nil {
		t.Fatalf("build tree: %v", err)
	}
	if len(tree.Children) != 2 {
		t.Fatalf("want 2 children, got %d", len(tree.Children))
	}
	if _, err := BuildTree(fixtureProcs(), 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestFilterKeepsAncestors(t *testing.T) {
	tree, err := BuildTree(fixtureProcs(), 1)
	if err != nil {
		t.Fatalf("build tree: %v", err)
	}
	got := Filter(tree, "WORKER", 3)
	if got == nil {
		t.Fatal("filter dropped the whole tree")
	}
	if got.Proc.Name != "systemd" {
		t.Fatalf("want root kept as path, got %q", got.Proc.Name)
	}
	if len(got.Children) != 1 || got.Children[0].Proc.Name != "named" {
		t.Fatalf("unexpected children: %+v", got.Children)
	}
	if got.Children[0].Children[0].Proc.Name != "named-worker" {
		t.Fatal("match missing from filtered tree")
	}
}

func TestFilterDepthLimit(t *testing.T) {
	tree, err := BuildTree(fixtureProcs(), 1)
	if err != nil {
		t.Fatalf("build tree: %v", err)
	}
	got := Filter(tree, "", 1)
	if got == nil {
		t.Fatal("empty match must keep the root")
	}
	for _, child := range got.Children {
		if len(child.Children) != 0 {
			t.Fatalf("depth 1 kept grandchildren under %q", child.Proc.Name)
		}
	}
}

func TestRenderASCII(t *testing.T) {
	tree, err := BuildTree(fixtureProcs(), 42)
	if err != nil {
		t.Fatalf("build tree: %v", err)
	}
	var buf bytes.Buffer
	if err := Render(&buf, Filter(tree, "", 1)); err != nil {
		t.Fatalf("render: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	want := []string{"42 named (S)", "`-- 77 named-worker (R)"}
	if len(lines) != len(want) {
		t.Fatalf("want %d lines, got %d: %q", len(want), len(lines), lines)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("line %d: want %q, got %q", i, want[i], lines[i])
		}
	}
}
