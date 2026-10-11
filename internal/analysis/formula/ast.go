package formula

import (
	"encoding/json"
	"errors"
	"fmt"
)

// NodeType identifies AST node types.
type NodeType string

const (
	NodeConst          NodeType = "const"
	NodeFeature        NodeType = "feature"
	NodeUnary          NodeType = "unary"
	NodeBinary         NodeType = "binary"
	NodeSeries         NodeType = "series"
	NodeCrossSectional NodeType = "cross_sectional"
	NodeConditional    NodeType = "conditional"
)

// Node is the common interface implemented by all AST expressions.
type Node interface {
	Type() NodeType
	Validate(depth int, maxDepth int) error
	String() string
}

// Formula represents a complete parsed formula specification.
type Formula struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Root        Node   `json:"root"`
}

// UnmarshalJSON implements custom deserialization for Formula.
func (f *Formula) UnmarshalJSON(data []byte) error {
	type formulaAlias struct {
		ID          string          `json:"id,omitempty"`
		Name        string          `json:"name,omitempty"`
		Description string          `json:"description,omitempty"`
		Root        json.RawMessage `json:"root"`
	}

	var alias formulaAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}

	f.ID = alias.ID
	f.Name = alias.Name
	f.Description = alias.Description

	if len(alias.Root) == 0 {
		return errors.New("formula root cannot be empty")
	}

	node, err := ParseNode(alias.Root)
	if err != nil {
		return err
	}
	f.Root = node
	return nil
}

// ConstNode represents a constant numeric value.
type ConstNode struct {
	Value float64 `json:"value"`
}

func (n *ConstNode) Type() NodeType { return NodeConst }
func (n *ConstNode) Validate(depth, maxDepth int) error {
	if depth > maxDepth {
		return fmt.Errorf("maximum AST depth %d exceeded at const node", maxDepth)
	}
	return nil
}
func (n *ConstNode) String() string { return fmt.Sprintf("%g", n.Value) }

// FeatureNode represents a reference to a registered feature (e.g. "sma_20", "rsi_14").
type FeatureNode struct {
	Name string `json:"name"`
}

func (n *FeatureNode) Type() NodeType { return NodeFeature }
func (n *FeatureNode) Validate(depth, maxDepth int) error {
	if depth > maxDepth {
		return fmt.Errorf("maximum AST depth %d exceeded at feature node", maxDepth)
	}
	if n.Name == "" {
		return errors.New("feature node name cannot be empty")
	}
	return nil
}
func (n *FeatureNode) String() string { return n.Name }

// UnaryOp defines allowed unary operations.
type UnaryOp string

const (
	OpNeg  UnaryOp = "neg"
	OpAbs  UnaryOp = "abs"
	OpLog  UnaryOp = "log"
	OpSqrt UnaryOp = "sqrt"
	OpSign UnaryOp = "sign"
)

// UnaryNode represents a unary operation applied to an argument node.
type UnaryNode struct {
	Op  UnaryOp `json:"op"`
	Arg Node    `json:"arg"`
}

func (n *UnaryNode) Type() NodeType { return NodeUnary }
func (n *UnaryNode) Validate(depth, maxDepth int) error {
	if depth > maxDepth {
		return fmt.Errorf("maximum AST depth %d exceeded at unary node", maxDepth)
	}
	switch n.Op {
	case OpNeg, OpAbs, OpLog, OpSqrt, OpSign:
	default:
		return fmt.Errorf("unsupported unary operator: %s", n.Op)
	}
	if n.Arg == nil {
		return errors.New("unary argument cannot be nil")
	}
	return n.Arg.Validate(depth+1, maxDepth)
}
func (n *UnaryNode) String() string { return fmt.Sprintf("%s(%s)", n.Op, n.Arg) }

// BinaryOp defines allowed binary operations.
type BinaryOp string

const (
	OpAdd BinaryOp = "+"
	OpSub BinaryOp = "-"
	OpMul BinaryOp = "*"
	OpDiv BinaryOp = "/"
	OpGt  BinaryOp = ">"
	OpLt  BinaryOp = "<"
	OpGte BinaryOp = ">="
	OpLte BinaryOp = "<="
	OpEq  BinaryOp = "=="
	OpNeq BinaryOp = "!="
)

// BinaryNode represents a binary operation on left and right nodes.
type BinaryNode struct {
	Op    BinaryOp `json:"op"`
	Left  Node     `json:"left"`
	Right Node     `json:"right"`
}

func (n *BinaryNode) Type() NodeType { return NodeBinary }
func (n *BinaryNode) Validate(depth, maxDepth int) error {
	if depth > maxDepth {
		return fmt.Errorf("maximum AST depth %d exceeded at binary node", maxDepth)
	}
	switch n.Op {
	case OpAdd, OpSub, OpMul, OpDiv, OpGt, OpLt, OpGte, OpLte, OpEq, OpNeq:
	default:
		return fmt.Errorf("unsupported binary operator: %s", n.Op)
	}
	if n.Left == nil || n.Right == nil {
		return errors.New("binary node left and right operands cannot be nil")
	}
	if err := n.Left.Validate(depth+1, maxDepth); err != nil {
		return err
	}
	return n.Right.Validate(depth+1, maxDepth)
}
func (n *BinaryNode) String() string { return fmt.Sprintf("(%s %s %s)", n.Left, n.Op, n.Right) }

// SeriesOp defines time-series operations.
type SeriesOp string

const (
	OpLag         SeriesOp = "lag"
	OpDelta       SeriesOp = "delta"
	OpRollingMean SeriesOp = "rolling_mean"
	OpRollingStd  SeriesOp = "rolling_std"
	OpRollingMin  SeriesOp = "rolling_min"
	OpRollingMax  SeriesOp = "rolling_max"
)

// SeriesNode represents time-series lag or rolling window transformations.
type SeriesNode struct {
	Op     SeriesOp `json:"op"`
	Window int      `json:"window"`
	Arg    Node     `json:"arg"`
}

func (n *SeriesNode) Type() NodeType { return NodeSeries }
func (n *SeriesNode) Validate(depth, maxDepth int) error {
	if depth > maxDepth {
		return fmt.Errorf("maximum AST depth %d exceeded at series node", maxDepth)
	}
	switch n.Op {
	case OpLag, OpDelta, OpRollingMean, OpRollingStd, OpRollingMin, OpRollingMax:
	default:
		return fmt.Errorf("unsupported series operator: %s", n.Op)
	}
	if n.Window <= 0 || n.Window > 250 {
		return fmt.Errorf("series operator window must be between 1 and 250, got %d", n.Window)
	}
	if n.Arg == nil {
		return errors.New("series argument cannot be nil")
	}
	return n.Arg.Validate(depth+1, maxDepth)
}
func (n *SeriesNode) String() string { return fmt.Sprintf("%s(%s, %d)", n.Op, n.Arg, n.Window) }

// CrossSectionalOp defines daily market cross-sectional operations across symbols.
type CrossSectionalOp string

const (
	OpRank       CrossSectionalOp = "rank"
	OpZScore     CrossSectionalOp = "zscore"
	OpWinsorize  CrossSectionalOp = "winsorize"
	OpNeutralize CrossSectionalOp = "neutralize"
)

// CrossSectionalNode represents cross-sectional ranking, zscoring, winsorizing, or neutralizing.
type CrossSectionalNode struct {
	Op      CrossSectionalOp `json:"op"`
	Arg     Node             `json:"arg"`
	GroupBy string           `json:"group_by,omitempty"` // "sector" or "market" (default: "market")
}

func (n *CrossSectionalNode) Type() NodeType { return NodeCrossSectional }
func (n *CrossSectionalNode) Validate(depth, maxDepth int) error {
	if depth > maxDepth {
		return fmt.Errorf("maximum AST depth %d exceeded at cross sectional node", maxDepth)
	}
	switch n.Op {
	case OpRank, OpZScore, OpWinsorize, OpNeutralize:
	default:
		return fmt.Errorf("unsupported cross-sectional operator: %s", n.Op)
	}
	if n.Arg == nil {
		return errors.New("cross-sectional argument cannot be nil")
	}
	return n.Arg.Validate(depth+1, maxDepth)
}
func (n *CrossSectionalNode) String() string {
	if n.GroupBy != "" {
		return fmt.Sprintf("%s(%s, group=%s)", n.Op, n.Arg, n.GroupBy)
	}
	return fmt.Sprintf("%s(%s)", n.Op, n.Arg)
}

// ConditionalOp defines conditional branches or boundary clamping.
type ConditionalOp string

const (
	OpIfElse ConditionalOp = "if_else"
	OpClip   ConditionalOp = "clip"
)

// ConditionalNode represents if_else branching or clip boundary clamping.
type ConditionalNode struct {
	Op   ConditionalOp `json:"op"`
	Cond Node          `json:"cond,omitempty"` // For if_else: true if > 0
	Then Node          `json:"then,omitempty"` // For if_else
	Else Node          `json:"else,omitempty"` // For if_else
	Arg  Node          `json:"arg,omitempty"`  // For clip
	Min  Node          `json:"min,omitempty"`  // For clip
	Max  Node          `json:"max,omitempty"`  // For clip
}

func (n *ConditionalNode) Type() NodeType { return NodeConditional }
func (n *ConditionalNode) Validate(depth, maxDepth int) error {
	if depth > maxDepth {
		return fmt.Errorf("maximum AST depth %d exceeded at conditional node", maxDepth)
	}
	switch n.Op {
	case OpIfElse:
		if n.Cond == nil || n.Then == nil || n.Else == nil {
			return errors.New("if_else conditional requires cond, then, and else nodes")
		}
		if err := n.Cond.Validate(depth+1, maxDepth); err != nil {
			return err
		}
		if err := n.Then.Validate(depth+1, maxDepth); err != nil {
			return err
		}
		return n.Else.Validate(depth+1, maxDepth)
	case OpClip:
		if n.Arg == nil || n.Min == nil || n.Max == nil {
			return errors.New("clip conditional requires arg, min, and max nodes")
		}
		if err := n.Arg.Validate(depth+1, maxDepth); err != nil {
			return err
		}
		if err := n.Min.Validate(depth+1, maxDepth); err != nil {
			return err
		}
		return n.Max.Validate(depth+1, maxDepth)
	default:
		return fmt.Errorf("unsupported conditional operator: %s", n.Op)
	}
}
func (n *ConditionalNode) String() string {
	if n.Op == OpIfElse {
		return fmt.Sprintf("if(%s) then(%s) else(%s)", n.Cond, n.Then, n.Else)
	}
	return fmt.Sprintf("clip(%s, min=%s, max=%s)", n.Arg, n.Min, n.Max)
}
