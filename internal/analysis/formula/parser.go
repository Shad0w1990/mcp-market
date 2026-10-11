package formula

import (
	"encoding/json"
	"errors"
	"fmt"

	"mcp-market/internal/analysis/features"
)

const (
	DefaultMaxDepth = 10
	DefaultMaxNodes = 50
)

type nodeHeader struct {
	Type NodeType `json:"type"`
}

// ParseNode parses a raw JSON message into a typed Node.
func ParseNode(raw []byte) (Node, error) {
	var h nodeHeader
	if err := json.Unmarshal(raw, &h); err != nil {
		return nil, fmt.Errorf("invalid node JSON: %w", err)
	}

	switch h.Type {
	case NodeConst:
		var n ConstNode
		if err := json.Unmarshal(raw, &n); err != nil {
			return nil, err
		}
		return &n, nil

	case NodeFeature:
		var n FeatureNode
		if err := json.Unmarshal(raw, &n); err != nil {
			return nil, err
		}
		return &n, nil

	case NodeUnary:
		var aux struct {
			Op  UnaryOp         `json:"op"`
			Arg json.RawMessage `json:"arg"`
		}
		if err := json.Unmarshal(raw, &aux); err != nil {
			return nil, err
		}
		argNode, err := ParseNode(aux.Arg)
		if err != nil {
			return nil, err
		}
		return &UnaryNode{Op: aux.Op, Arg: argNode}, nil

	case NodeBinary:
		var aux struct {
			Op    BinaryOp        `json:"op"`
			Left  json.RawMessage `json:"left"`
			Right json.RawMessage `json:"right"`
		}
		if err := json.Unmarshal(raw, &aux); err != nil {
			return nil, err
		}
		leftNode, err := ParseNode(aux.Left)
		if err != nil {
			return nil, err
		}
		rightNode, err := ParseNode(aux.Right)
		if err != nil {
			return nil, err
		}
		return &BinaryNode{Op: aux.Op, Left: leftNode, Right: rightNode}, nil

	case NodeSeries:
		var aux struct {
			Op     SeriesOp        `json:"op"`
			Window int             `json:"window"`
			Arg    json.RawMessage `json:"arg"`
		}
		if err := json.Unmarshal(raw, &aux); err != nil {
			return nil, err
		}
		argNode, err := ParseNode(aux.Arg)
		if err != nil {
			return nil, err
		}
		return &SeriesNode{Op: aux.Op, Window: aux.Window, Arg: argNode}, nil

	case NodeCrossSectional:
		var aux struct {
			Op      CrossSectionalOp `json:"op"`
			Arg     json.RawMessage  `json:"arg"`
			GroupBy string           `json:"group_by"`
		}
		if err := json.Unmarshal(raw, &aux); err != nil {
			return nil, err
		}
		argNode, err := ParseNode(aux.Arg)
		if err != nil {
			return nil, err
		}
		return &CrossSectionalNode{Op: aux.Op, Arg: argNode, GroupBy: aux.GroupBy}, nil

	case NodeConditional:
		var aux struct {
			Op   ConditionalOp   `json:"op"`
			Cond json.RawMessage `json:"cond"`
			Then json.RawMessage `json:"then"`
			Else json.RawMessage `json:"else"`
			Arg  json.RawMessage `json:"arg"`
			Min  json.RawMessage `json:"min"`
			Max  json.RawMessage `json:"max"`
		}
		if err := json.Unmarshal(raw, &aux); err != nil {
			return nil, err
		}

		res := &ConditionalNode{Op: aux.Op}
		if aux.Op == OpIfElse {
			condNode, err := ParseNode(aux.Cond)
			if err != nil {
				return nil, err
			}
			thenNode, err := ParseNode(aux.Then)
			if err != nil {
				return nil, err
			}
			elseNode, err := ParseNode(aux.Else)
			if err != nil {
				return nil, err
			}
			res.Cond, res.Then, res.Else = condNode, thenNode, elseNode
		} else if aux.Op == OpClip {
			argNode, err := ParseNode(aux.Arg)
			if err != nil {
				return nil, err
			}
			minNode, err := ParseNode(aux.Min)
			if err != nil {
				return nil, err
			}
			maxNode, err := ParseNode(aux.Max)
			if err != nil {
				return nil, err
			}
			res.Arg, res.Min, res.Max = argNode, minNode, maxNode
		}
		return res, nil

	default:
		return nil, fmt.Errorf("unknown node type: %s", h.Type)
	}
}

// ParseFormula parses JSON into a validated Formula.
func ParseFormula(data []byte, reg *features.Registry) (*Formula, error) {
	var f Formula
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("failed to unmarshal formula: %w", err)
	}

	if f.Root == nil {
		return nil, errors.New("formula must contain a non-nil root node")
	}

	// 1. Validate structure & depth
	if err := f.Root.Validate(1, DefaultMaxDepth); err != nil {
		return nil, fmt.Errorf("formula AST validation error: %w", err)
	}

	// 2. Count total nodes
	nodeCount := countNodes(f.Root)
	if nodeCount > DefaultMaxNodes {
		return nil, fmt.Errorf("formula exceeds max node limit (%d > %d)", nodeCount, DefaultMaxNodes)
	}

	// 3. Validate features against registry
	if reg != nil {
		if err := validateFeatures(f.Root, reg); err != nil {
			return nil, err
		}
	}

	return &f, nil
}

func countNodes(n Node) int {
	if n == nil {
		return 0
	}
	switch v := n.(type) {
	case *ConstNode, *FeatureNode:
		return 1
	case *UnaryNode:
		return 1 + countNodes(v.Arg)
	case *BinaryNode:
		return 1 + countNodes(v.Left) + countNodes(v.Right)
	case *SeriesNode:
		return 1 + countNodes(v.Arg)
	case *CrossSectionalNode:
		return 1 + countNodes(v.Arg)
	case *ConditionalNode:
		if v.Op == OpIfElse {
			return 1 + countNodes(v.Cond) + countNodes(v.Then) + countNodes(v.Else)
		}
		return 1 + countNodes(v.Arg) + countNodes(v.Min) + countNodes(v.Max)
	default:
		return 1
	}
}

func validateFeatures(n Node, reg *features.Registry) error {
	if n == nil {
		return nil
	}
	switch v := n.(type) {
	case *FeatureNode:
		if _, ok := reg.ResolveOrGenerate(v.Name); !ok {
			return fmt.Errorf("unknown feature referenced in formula: %s", v.Name)
		}
		return nil
	case *UnaryNode:
		return validateFeatures(v.Arg, reg)
	case *BinaryNode:
		if err := validateFeatures(v.Left, reg); err != nil {
			return err
		}
		return validateFeatures(v.Right, reg)
	case *SeriesNode:
		return validateFeatures(v.Arg, reg)
	case *CrossSectionalNode:
		return validateFeatures(v.Arg, reg)
	case *ConditionalNode:
		if v.Op == OpIfElse {
			if err := validateFeatures(v.Cond, reg); err != nil {
				return err
			}
			if err := validateFeatures(v.Then, reg); err != nil {
				return err
			}
			return validateFeatures(v.Else, reg)
		}
		if err := validateFeatures(v.Arg, reg); err != nil {
			return err
		}
		if err := validateFeatures(v.Min, reg); err != nil {
			return err
		}
		return validateFeatures(v.Max, reg)
	default:
		return nil
	}
}

// ExtractReferencedFeatures extracts a unique list of feature IDs referenced anywhere in the formula.
func ExtractReferencedFeatures(n Node) []string {
	seen := make(map[string]bool)
	var list []string

	var traverse func(node Node)
	traverse = func(node Node) {
		if node == nil {
			return
		}
		switch v := node.(type) {
		case *FeatureNode:
			if !seen[v.Name] {
				seen[v.Name] = true
				list = append(list, v.Name)
			}
		case *UnaryNode:
			traverse(v.Arg)
		case *BinaryNode:
			traverse(v.Left)
			traverse(v.Right)
		case *SeriesNode:
			traverse(v.Arg)
		case *CrossSectionalNode:
			traverse(v.Arg)
		case *ConditionalNode:
			if v.Op == OpIfElse {
				traverse(v.Cond)
				traverse(v.Then)
				traverse(v.Else)
			} else {
				traverse(v.Arg)
				traverse(v.Min)
				traverse(v.Max)
			}
		}
	}

	traverse(n)
	return list
}
