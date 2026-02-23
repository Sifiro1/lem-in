package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type pathInfo struct {
	rooms []string
	ants  int
}

// Run finds paths, assigns ants, simulates and prints.
func Run(farm *Farm) error {
	adj := farm.adjacency()
	graph := Graph(adj)
	paths := graph.FindDisjointPaths(farm.Start, farm.End, farm.Ants)
	if len(paths) == 0 {
		return fmt.Errorf("ERROR: invalid data format, no path between start and end")
	}

	pathLengths := make([]int, len(paths))
	for i, p := range paths {
		pathLengths[i] = len(p)
	}
	antsPerPath := assignAnts(farm.Ants, pathLengths)

	activePaths := make([]pathInfo, 0, len(paths))
	for i := range paths {
		if antsPerPath[i] > 0 {
			activePaths = append(activePaths, pathInfo{paths[i], antsPerPath[i]})
		}
	}

	fmt.Println(farm.Ants)
	printInputSection(farm)
	fmt.Println()

	moves := simulate(activePaths)
	for _, line := range moves {
		fmt.Println(line)
	}
	return nil
}

// assignAnts distributes n ants over paths with given lengths to minimize total turns.
// Turns for path i = (length[i]-1) + (ants[i]-1) = length[i] + ants[i] - 2.
// We want to minimize T = max_i(length[i] + ants[i] - 2) with sum(ants) = n.
// Optimal: balance so length[i]+ants[i] are equal where possible. T = (n + sum(lengths) - 2*k) / k.
func assignAnts(n int, lengths []int) []int {
	k := len(lengths)
	if k == 0 {
		return nil
	}
	sumL := 0
	for _, L := range lengths {
		sumL += L
	}
	// Target turns T: we want a_i = T - L_i + 2 >= 0 and sum(a_i) = n.
	// So T >= (n + sumL - 2*k) / k. Take T = ceil((n + sumL - 2*k) / k).
	T := (n + sumL - 2*k)
	if T < 0 {
		T = 0
	}
	if T%k != 0 {
		T = T/k + 1
	} else {
		T = T / k
	}
	counts := make([]int, k)
	for i := range counts {
		a := T - lengths[i] + 2
		if a < 0 {
			a = 0
		}
		counts[i] = a
	}
	sum := 0
	for _, c := range counts {
		sum += c
	}
	// Adjust: if sum > n reduce; if sum < n add to path that minimizes length+count
	for sum > n {
		worst := 0
		for i := 1; i < k; i++ {
			if counts[i] > 0 && (counts[worst] == 0 || lengths[i]+counts[i] > lengths[worst]+counts[worst]) {
				worst = i
			}
		}
		if counts[worst] == 0 {
			break
		}
		counts[worst]--
		sum--
	}
	for sum < n {
		best := 0
		for i := 1; i < k; i++ {
			if lengths[i]+counts[i] < lengths[best]+counts[best] {
				best = i
			}
		}
		counts[best]++
		sum++
	}
	return counts
}

func endRoom(paths []pathInfo) string {
	if len(paths) == 0 {
		return ""
	}
	return paths[0].rooms[len(paths[0].rooms)-1]
}

// simulate returns one line per turn: "L1-room L2-room ..."
func simulate(paths []pathInfo) []string {
	if len(paths) == 0 {
		return nil
	}
	type antState struct {
		pathIdx int
		roomIdx int
	}
	antNum := 1
	antStateMap := make(map[int]antState)
	for pi, p := range paths {
		for a := 0; a < p.ants; a++ {
			antStateMap[antNum] = antState{pathIdx: pi, roomIdx: 0}
			antNum++
		}
	}
	totalAnts := antNum - 1
	end := endRoom(paths)

	var lines []string
	for {
		occupied := make(map[string]bool)
		for a := 1; a <= totalAnts; a++ {
			st := antStateMap[a]
			room := paths[st.pathIdx].rooms[st.roomIdx]
			occupied[room] = true
		}
		// Process ants from front to back (by position along path) so moving front ant frees room for the next
		antOrder := make([]int, 0, totalAnts)
		for a := 1; a <= totalAnts; a++ {
			antOrder = append(antOrder, a)
		}
		sort.Slice(antOrder, func(i, j int) bool {
			pi, pj := antStateMap[antOrder[i]].pathIdx, antStateMap[antOrder[j]].pathIdx
			ri, rj := antStateMap[antOrder[i]].roomIdx, antStateMap[antOrder[j]].roomIdx
			if pi != pj {
				return pi < pj
			}
			return ri > rj // higher roomIdx (closer to end) first
		})
		targeted := make(map[string]bool)
		usedEdges := make(map[string]bool) // tunnel can only be used once per turn
		edgeKey := func(a, b string) string {
			if a > b {
				a, b = b, a
			}
			return a + "-" + b
		}
		var turnMoves []struct {
			ant  int
			room string
		}
		for _, a := range antOrder {
			st := antStateMap[a]
			p := paths[st.pathIdx].rooms
			if st.roomIdx >= len(p)-1 {
				continue
			}
			nextRoom := p[st.roomIdx+1]
			currentRoom := p[st.roomIdx]
			edge := edgeKey(currentRoom, nextRoom)
			if usedEdges[edge] {
				continue
			}
			if nextRoom == end {
				turnMoves = append(turnMoves, struct {
					ant  int
					room string
				}{a, nextRoom})
				usedEdges[edge] = true
				occupied[currentRoom] = false
			} else if !occupied[nextRoom] && !targeted[nextRoom] {
				targeted[nextRoom] = true
				usedEdges[edge] = true
				turnMoves = append(turnMoves, struct {
					ant  int
					room string
				}{a, nextRoom})
				occupied[currentRoom] = false
				occupied[nextRoom] = true
			}
		}
		if len(turnMoves) == 0 {
			break
		}
		parts := make([]string, 0, len(turnMoves))
		for _, m := range turnMoves {
			parts = append(parts, fmt.Sprintf("L%d-%s", m.ant, m.room))
		}
		for _, m := range turnMoves {
			st := antStateMap[m.ant]
			antStateMap[m.ant] = antState{st.pathIdx, st.roomIdx + 1}
		}
		lines = append(lines, strings.Join(parts, " "))
	}
	return lines
}

func printInputSection(farm *Farm) {
	skippedAnts := false
	for _, line := range farm.RawLines {
		trimmed := strings.TrimSpace(line)
		if !skippedAnts && trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			if _, err := strconv.Atoi(trimmed); err == nil && len(strings.Fields(trimmed)) == 1 {
				skippedAnts = true
				continue
			}
		}
		fmt.Println(line)
	}
}
