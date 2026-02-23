# lem-in

Digital ant farm: find the quickest way to move N ants from the start room to the end room through a colony (rooms and tunnels).

## Requirements

- **Go 1.21+**
- Only standard library (no external packages)

## Usage

```bash
go run . <file>
```

Example:

```bash
go run . example00.txt
```

The program reads the ant farm from the given file and prints:

1. The number of ants  
2. The rooms and links (same as in the file)  
3. One line per turn with ant moves in the form `Lx-y` (ant x moves to room y)

## Input format

- First non-comment line: number of ants (positive integer)
- Rooms: `name coord_x coord_y` (e.g. `Room1 0 3`)
- Commands: `##start` and `##end` — the next line is the start/end room
- Links: `name1-name2` (e.g. `0-2`)
- Lines starting with `#` are comments (except `##start` and `##end`)

## Rules

- All ants start in `##start` and must reach `##end`
- At most one ant per room at a time (except start and end)
- Each tunnel can be used at most once per turn
- Each ant moves at most once per turn

## Errors

On invalid input the program prints to stderr:

- `ERROR: invalid data format`
- Or a more specific message, e.g.:
  - `ERROR: invalid data format, invalid number of Ants`
  - `ERROR: invalid data format, no start room found`
  - `ERROR: invalid data format, no end room found`
  - `ERROR: invalid data format, links to unknown rooms`
  - `ERROR: invalid data format, no path between start and end`

## Tests

```bash
go test -v ./...
```

## Project structure

- `main.go` — entry point, reads file and runs solver  
- `parser.go` — parses input and validates farm  
- `graph.go` — graph, BFS, edge-disjoint path finding  
- `solver.go` — ant assignment and turn-by-turn simulation  
- `*_test.go` — unit tests

## Algorithm

1. **Parse** the file: ants, rooms (with ##start/##end), links.  
2. **Build** an undirected graph and check that a path exists.  
3. **Find** edge-disjoint paths (shortest first, then remove path edges and repeat).  
4. **Assign** ants to paths to minimize number of turns (balance path lengths).  
5. **Simulate** turn by turn: each ant can move along its path if the next room is free and the tunnel is unused this turn; process ants from front to back so moving one frees the room for the next.
