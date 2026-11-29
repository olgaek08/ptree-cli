// Package proctree reads process metadata from procfs and assembles a
// parent/child tree that can be filtered by name and depth.
package proctree

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Proc holds the status fields ptree needs to render a process.
type Proc struct {
	PID   int
	PPID  int
	Name  string
	State string
}

// Node is one process plus the children kept after filtering.
type Node struct {
	Proc     Proc
	Children []*Node
}

// ErrNotFound reports a root pid that is absent from the snapshot.
var ErrNotFound = errors.New("process not found")

// ParseStatus scans a status file and returns the fields used for rendering.
func ParseStatus(r io.Reader) (Proc, error) {
	proc := Proc{PID: -1, PPID: -1}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		switch key {
		case "Name":
			proc.Name = value
		case "State":
			proc.State = value
		case "PPid":
			ppid, err := strconv.Atoi(value)
			if err != nil {
				return Proc{}, fmt.Errorf("parse ppid %q: %w", value, err)
			}
			proc.PPID = ppid
		}
	}
	if err := scanner.Err(); err != nil {
		return Proc{}, fmt.Errorf("scan status: %w", err)
	}
	if proc.Name == "" {
		return Proc{}, errors.New("status has no Name field")
	}
	return proc, nil
}

// Snapshot loads every readable process under root. Entries that exit while
// the directory is walked are skipped rather than failing the whole scan.
func Snapshot(root string) ([]Proc, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", root, err)
	}
	procs := make([]Proc, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		proc, err := loadProc(root, pid)
		if err != nil {
			continue
		}
		proc.PID = pid
		procs = append(procs, proc)
	}
	sort.Slice(procs, func(i, j int) bool { return procs[i].PID < procs[j].PID })
	return procs, nil
}

func loadProc(root string, pid int) (Proc, error) {
	file, err := os.Open(filepath.Join(root, strconv.Itoa(pid), "status"))
	if err != nil {
		return Proc{}, err
	}
	defer file.Close()
	return ParseStatus(file)
}

// BuildTree groups procs by parent and returns the subtree rooted at rootPID.
func BuildTree(procs []Proc, rootPID int) (*Node, error) {
	byPID := make(map[int]Proc, len(procs))
	children := make(map[int][]Proc, len(procs))
	for _, proc := range procs {
		byPID[proc.PID] = proc
		children[proc.PPID] = append(children[proc.PPID], proc)
	}
	root, ok := byPID[rootPID]
	if !ok {
		return nil, fmt.Errorf("pid %d: %w", rootPID, ErrNotFound)
	}
	return buildNode(root, children, make(map[int]bool)), nil
}

func buildNode(proc Proc, children map[int][]Proc, seen map[int]bool) *Node {
	node := &Node{Proc: proc}
	if seen[proc.PID] {
		return node
	}
	seen[proc.PID] = true
	for _, child := range children[proc.PID] {
		node.Children = append(node.Children, buildNode(child, children, seen))
	}
	return node
}

// Filter keeps nodes whose name contains match (case-insensitive) and prunes
// branches deeper than depth. A negative depth keeps the whole subtree, and a
// node without a match of its own survives when a descendant matched.
func Filter(node *Node, match string, depth int) *Node {
	if node == nil {
		return nil
	}
	needle := strings.ToLower(match)
	var kids []*Node
	if depth != 0 {
		next := depth
		if depth > 0 {
			next = depth - 1
		}
		for _, child := range node.Children {
			if kept := Filter(child, match, next); kept != nil {
				kids = append(kids, kept)
			}
		}
	}
	matched := needle == "" || strings.Contains(strings.ToLower(node.Proc.Name), needle)
	if !matched && len(kids) == 0 {
		return nil
	}
	return &Node{Proc: node.Proc, Children: kids}
}

// Render writes an ASCII tree, one process per line.
func Render(w io.Writer, node *Node) error {
	if node == nil {
		return nil
	}
	writer := bufio.NewWriter(w)
	renderNode(writer, node, "", true, true)
	return writer.Flush()
}

func renderNode(w *bufio.Writer, node *Node, prefix string, last, root bool) {
	if root {
		fmt.Fprintf(w, "%d %s (%s)\n", node.Proc.PID, node.Proc.Name, node.Proc.State)
	} else {
		branch := "|-- "
		childPrefix := prefix + "|   "
		if last {
			branch = "`-- "
			childPrefix = prefix + "    "
		}
		fmt.Fprintf(w, "%s%s%d %s (%s)\n", prefix, branch, node.Proc.PID, node.Proc.Name, node.Proc.State)
		prefix = childPrefix
	}
	for i, child := range node.Children {
		renderNode(w, child, prefix, i == len(node.Children)-1, false)
	}
}
