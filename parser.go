package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// Farm holds parsed ant farm data.
type Farm struct {
	Ants    int
	Rooms   []Room
	Links   []Link
	Start   string
	End     string
	RawLines []string // original lines for output
}

type Room struct {
	Name string
	X    int
	Y    int
}

type Link struct {
	From string
	To   string
}

// ParseInput parses the ant farm description and returns Farm or an error.
func ParseInput(input string) (*Farm, error) {
	lines := splitLines(input)
	if len(lines) == 0 {
		return nil, fmt.Errorf("ERROR: invalid data format")
	}
	farm := &Farm{RawLines: lines}
	// First non-empty, non-comment line must be number of ants
	var i int
	for i = 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		break
	}
	if i >= len(lines) {
		return nil, fmt.Errorf("ERROR: invalid data format, invalid number of Ants")
	}
	ants, err := strconv.Atoi(strings.TrimSpace(lines[i]))
	if err != nil || ants <= 0 {
		return nil, fmt.Errorf("ERROR: invalid data format, invalid number of Ants")
	}
	farm.Ants = ants
	i++

	roomNames := make(map[string]bool)
	expectStart := false
	expectEnd := false

	for i < len(lines) {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			i++
			continue
		}
		if line == "##start" {
			expectStart = true
			i++
			continue
		}
		if line == "##end" {
			expectEnd = true
			i++
			continue
		}
		if strings.HasPrefix(line, "#") {
			i++
			continue
		}
		// Link: "a-b"
		if strings.Contains(line, "-") && !strings.Contains(line, " ") {
			parts := strings.SplitN(line, "-", 2)
			if len(parts) != 2 {
				return nil, fmt.Errorf("ERROR: invalid data format")
			}
			from, to := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
			if from == "" || to == "" || from == to {
				return nil, fmt.Errorf("ERROR: invalid data format")
			}
			farm.Links = append(farm.Links, Link{From: from, To: to})
			i++
			continue
		}
		// Room: "name x y"
		parts := strings.Fields(line)
		if len(parts) != 3 {
			return nil, fmt.Errorf("ERROR: invalid data format")
		}
		name := parts[0]
		if name[0] == 'L' || name[0] == '#' {
			return nil, fmt.Errorf("ERROR: invalid data format")
		}
		if strings.Contains(name, "-") {
			return nil, fmt.Errorf("ERROR: invalid data format")
		}
		for _, r := range name {
			if !unicode.IsPrint(r) || unicode.IsSpace(r) {
				return nil, fmt.Errorf("ERROR: invalid data format")
			}
		}
		x, err1 := strconv.Atoi(parts[1])
		y, err2 := strconv.Atoi(parts[2])
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("ERROR: invalid data format, rooms with invalid coordinates")
		}
		if roomNames[name] {
			return nil, fmt.Errorf("ERROR: invalid data format, duplicated room")
		}
		roomNames[name] = true
		farm.Rooms = append(farm.Rooms, Room{Name: name, X: x, Y: y})
		if expectStart {
			farm.Start = name
			expectStart = false
		}
		if expectEnd {
			farm.End = name
			expectEnd = false
		}
		i++
	}

	if farm.Start == "" {
		return nil, fmt.Errorf("ERROR: invalid data format, no start room found")
	}
	if farm.End == "" {
		return nil, fmt.Errorf("ERROR: invalid data format, no end room found")
	}
	if farm.Start == farm.End {
		return nil, fmt.Errorf("ERROR: invalid data format")
	}
	// Check links reference known rooms
	for _, l := range farm.Links {
		if !roomNames[l.From] || !roomNames[l.To] {
			return nil, fmt.Errorf("ERROR: invalid data format, links to unknown rooms")
		}
	}
	// Check path exists
	if !farm.hasPath() {
		return nil, fmt.Errorf("ERROR: invalid data format, no path between start and end")
	}
	return farm, nil
}

func (f *Farm) hasPath() bool {
	adj := f.adjacency()
	visited := make(map[string]bool)
	var dfs func(string) bool
	dfs = func(name string) bool {
		if name == f.End {
			return true
		}
		if visited[name] {
			return false
		}
		visited[name] = true
		for _, next := range adj[name] {
			if dfs(next) {
				return true
			}
		}
		return false
	}
	return dfs(f.Start)
}

func (f *Farm) adjacency() map[string][]string {
	adj := make(map[string][]string)
	for _, r := range f.Rooms {
		adj[r.Name] = nil
	}
	for _, l := range f.Links {
		adj[l.From] = append(adj[l.From], l.To)
		adj[l.To] = append(adj[l.To], l.From)
	}
	return adj
}

func splitLines(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		out = append(out, line)
	}
	return out
}
