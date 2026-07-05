package model

import "github.com/thinkbattleground/cce/core/model"

// Node wraps a domain symbol in the code-graph context.
type Node struct {
	Symbol model.Symbol
}

// Edge wraps a domain relationship in the code-graph context.
type Edge struct {
	Relationship model.Relationship
}

// Graph represents a memory-efficient compilation of code structures.
type Graph struct {
	Nodes map[string]*Node
	Edges []*Edge
}

func NewGraph() *Graph {
	return &Graph{
		Nodes: make(map[string]*Node),
		Edges: []*Edge{},
	}
}

func (g *Graph) AddNode(sym model.Symbol) {
	g.Nodes[sym.ID] = &Node{Symbol: sym}
}

func (g *Graph) AddEdge(rel model.Relationship) {
	g.Edges = append(g.Edges, &Edge{Relationship: rel})
}
