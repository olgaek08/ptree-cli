// Package proctree reads process metadata from procfs.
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
