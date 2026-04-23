# Choreo — Choreography and Dance Theory for Dependency Health Analysis

Choreo models your dependency graph as a company of dancers — moving through conceptual space, forming and dissolving ensembles, maintaining (or failing) spatial relationships, and executing choreographed movements over time.

## Install

```bash
go install github.com/mojomast/choreoussy/cmd/choreo@latest
```

Or clone and build locally:

```bash
git clone https://github.com/mojomast/choreoussy.git
cd choreoussy
go build -o choreo ./cmd/choreo
```

## Usage

```bash
# Spatial topology analysis
choreo --spatial graph.json

# Laban movement dynamics
choreo --laban history.json

# Contact improvisation (ad-hoc coupling)
choreo --contact graph.json

# Full report
choreo --report combined.json
```

Read from stdin by passing `-`:

```bash
cat graph.json | choreo --spatial -
```

### Input Formats

**Graph JSON** (`--spatial`, `--contact`, `--report`):

```json
{
  "nodes": [
    {"name": "pkg-a", "version": "1.0.0", "depth": 0},
    {"name": "pkg-b", "version": "2.0.0", "depth": 1}
  ],
  "edges": [
    {"source": "pkg-a", "target": "pkg-b"}
  ]
}
```

**History JSON** (`--laban`):

```json
[
  {
    "name": "pkg-a",
    "updates": [
      {"version": "1.0.0", "date": "2024-01-01", "is_breaking": false},
      {"version": "2.0.0", "date": "2024-06-01", "is_breaking": true}
    ]
  }
]
```

**Combined JSON** (`--report`):

```json
{
  "graph": { ... },
  "histories": [ ... ]
}
```

## Instruments

### 1. Spatial Choreographer

Analyzes dependency topology formation:

- **Spacing** — depth distribution evenness (wedge formation quality)
- **Centrality** — hub concentration (lower concentration = better ensemble)
- **Clustering** — local ensemble density
- **Reach** — downstream footprint distribution

### 2. Laban Movement Analyst

Scores package update dynamics using Laban Movement Analysis:

- **Weight** — breaking change frequency
- **Time** — update cadence regularity
- **Space** — version directional consistency
- **Flow** — update friction / CI gate density
- **Shape** — API surface change plasticity
- **Body** — internal cohesion proxy

### 3. Contact Improvisation Scanner

Detects hidden coupling between packages:

- **Jaccard** — similarity of transitive dependency sets
- **Intimacy** — weighted coupling score
- **Pas de Deux** — bidirectional tight coupling alert

## Test

```bash
go test ./...
```

## License

MIT
