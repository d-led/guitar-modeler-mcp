package xchange

import "fmt"

// Chain builds a serial signal chain: the input node, the blocks in play order,
// and the output node. Devices with a fixed chain and devices that reorder a
// list of blocks have the same shape, so every decoder that walks one list uses
// this rather than keeping its own node bookkeeping.
type Chain struct {
	nodes []Node
	edges []Edge
	next  int
}

// NewChain starts a chain at an input node and returns the builder with the
// input's id, so the first block knows where to connect.
func NewChain() (*Chain, string) {
	c := &Chain{}
	return c, c.add(KindInput, nil, "")
}

// Block appends a block after from and returns the new node's id. An empty
// model is not a block, so the chain stays where it is.
func (c *Chain) Block(from string, block Block) string {
	if block.Model == "" {
		return from
	}
	id := c.add(KindBlock, &block, "")
	c.Link(from, id)
	return id
}

// Effect appends an effect block, or nothing when the source device has no
// effect switched on there.
func (c *Chain) Effect(from, model string, enabled bool, params []Param) string {
	if model == "" || !enabled {
		return from
	}
	return c.Block(from, Block{Model: model, Role: RoleFX, Enabled: true, Params: params})
}

// Link joins two nodes.
func (c *Chain) Link(from, to string) {
	c.edges = append(c.edges, Edge{From: from, To: to})
}

// Graph ends the chain at an output node after from.
func (c *Chain) Graph(from string) Graph {
	output := c.add(KindOutput, nil, "")
	c.Link(from, output)
	return Graph{Input: c.nodes[0].ID, Output: output, Nodes: c.nodes, Edges: c.edges}
}

func (c *Chain) add(kind Kind, block *Block, lane string) string {
	c.next++
	id := fmt.Sprintf("n%d", c.next)
	c.nodes = append(c.nodes, Node{ID: id, Kind: kind, Block: block, Lane: lane})
	return id
}
