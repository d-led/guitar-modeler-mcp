package rig

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/assets"
)

// blockEnvelope mirrors the outer JSON of a .block file: the actual module
// definition is a JSON string in the Content field.
type blockEnvelope struct {
	Content string `json:"content"`
	Type    string `json:"type"`
}

// blockNodeFromJSON parses a .block file into a module Node.
func blockNodeFromJSON(raw []byte) (*Node, error) {
	var outer blockEnvelope
	if err := json.Unmarshal(raw, &outer); err != nil {
		return nil, fmt.Errorf("parse block envelope: %w", err)
	}
	var inner struct {
		Data map[string]*Node `json:"data"`
	}
	if err := json.Unmarshal([]byte(outer.Content), &inner); err != nil {
		return nil, fmt.Errorf("parse block content: %w", err)
	}
	for key, node := range inner.Data {
		if strings.EqualFold(key, outer.Type) {
			return node, nil
		}
	}
	for _, node := range inner.Data {
		return node, nil
	}
	return nil, fmt.Errorf("block %q has no module data", outer.Type)
}

// buildFXNode builds an effect module node from the device's factory default
// block, layering on the rig-only fields (PresetName, On, Colour).
func buildFXNode(name string, enabled bool, params map[string]any) (*Node, error) {
	raw, err := assets.DefaultBlock(strings.ToUpper(name))
	if err != nil {
		return nil, fmt.Errorf("no block definition for %q: %w", name, err)
	}
	node, err := blockNodeFromJSON(raw)
	if err != nil {
		return nil, err
	}

	node.ChildOrder = append([]string{"PresetName"}, node.ChildOrder...)
	node.ChildOrder = append(node.ChildOrder, "On", "Colour")
	if node.Children == nil {
		node.Children = make(map[string]*Item)
	}
	node.Children["PresetName"] = label("")
	node.Children["On"] = boolean(enabled)
	node.Children["Colour"] = str("Green")
	node.Type = "Node"

	applyParams(node.Children, params)
	return node, nil
}

// SlotModel is the module type a chain slot holds, with the instance number that
// tells two copies of one model apart removed: "AIR Delay 2" holds an AIR Delay,
// and so does "Amp 2". Case is kept, because a model name is matched against the
// catalogues as the device spells it.
func SlotModel(slot string) string {
	if i := strings.LastIndex(slot, " "); i > 0 && isInstanceNumber(slot[i+1:]) {
		return slot[:i]
	}
	return slot
}

// baseType maps a module instance name ("Amp 2", "IR (1024)", "Tape Echo")
// back to its device module type name as used by the embedded block catalog:
// the instance number is stripped and the name uppercased. Only a small
// trailing integer — a chain-slot instance index — is stripped, so model names
// that end in a larger number ("B Dist 7000") are preserved.
func baseType(name string) string { return strings.ToUpper(SlotModel(name)) }

// isInstanceNumber reports whether s is a chain-slot instance index (1..11).
func isInstanceNumber(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	n, err := strconv.Atoi(s)
	return err == nil && n >= 1 && n <= 11
}

// Defaults returns the factory default parameter values a module instance
// starts from before any rig-specific overrides, keyed by parameter name.
// Rig-only structural fields (PresetName, On, Colour) are excluded so a
// bypassed or recoloured module is not flagged. nil means the module type has
// no known default.
func Defaults(instanceName string) map[string]*Item {
	var node *Node
	switch base := baseType(instanceName); base {
	case "AMP":
		node = ampNode("", nil)
	case "CAB":
		node = cabNode("", "", nil)
	case "IR", "IR (1024)":
		node = irNode(true, nil)
	default:
		raw, err := assets.DefaultBlock(base)
		if err != nil {
			return nil
		}
		n, err := blockNodeFromJSON(raw)
		if err != nil {
			return nil
		}
		node = n
	}
	if node == nil {
		return nil
	}
	out := make(map[string]*Item, len(node.Children))
	for k, v := range node.Children {
		switch k {
		case "PresetName", "PresetName2", "On", "Colour":
			continue
		}
		out[k] = v
	}
	return out
}
