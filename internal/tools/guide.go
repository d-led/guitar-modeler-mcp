package tools

import (
	"fmt"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/docs"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
)

// The guide is served at three depths so a caller spends the context it needs
// and no more: the rule sheet that keeps a reading from being misread, the
// opening with a chapter index, or one chapter on its own.
const (
	depthBrief = "brief"
	depthCore  = "core"
	depthFull  = "full"
)

// guideText resolves a get_guide request. A topic wins over a depth, because
// asking for a chapter is already the narrowest request.
func guideText(topic, depth string) (string, error) {
	if depth == depthFull {
		return docs.Guide(), nil
	}
	if topic != "" {
		return chapterText(topic)
	}
	switch depth {
	case "", depthCore:
		return docs.Core(), nil
	case depthBrief:
		return mcp.ServerInstructions, nil
	default:
		return "", fmt.Errorf("unknown guide depth %q: use brief, core or full", depth)
	}
}

func chapterText(topic string) (string, error) {
	chapter, found := docs.Topic(topic)
	if !found {
		return "", fmt.Errorf("unknown guide topic %q: %s", topic, strings.Join(docs.Topics(), ", "))
	}
	return chapter, nil
}
