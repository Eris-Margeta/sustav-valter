package types

import (
	"time"
)

// NodeType represents whether a node is a file or a directory.
type NodeType int

const (
	NodeTypeFile NodeType = iota
	NodeTypeDirectory
)

// PatternType defines the strategy used to match an ignore rule.
type PatternType int

const (
	PatternTypeInvalid  PatternType = iota
	PatternTypeBasename             // Matches exact name (e.g., "node_modules")
	PatternTypePath                 // Matches specific path (e.g., "src/main.c")
	PatternTypeSuffix               // Matches extension (e.g., "*.log")
	PatternTypePrefix               // Matches prefix (e.g., "build/*")
)

// IgnoreRule represents a single rule parsed from .valterignore or defaults.
type IgnoreRule struct {
	Pattern    string
	Type       PatternType
	IsDirOnly  bool
	IsNegation bool // True if the rule starts with '!'
}

// Node represents a file or directory in the project tree.
type Node struct {
	Type         NodeType
	RelativePath string
	LastModified time.Time
	ContentSize  int64
	ContentOffset int64
	Children []*Node
	GeneratedID string
	diskPath string // Unexported absolute path
}

func (n *Node) SetDiskPath(path string) {
	n.diskPath = path
}

func (n *Node) GetDiskPath() string {
	return n.diskPath
}
