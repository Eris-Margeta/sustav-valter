package diff

import (
	"bytes"
	"fmt"
	"os"

	"github.com/Eris-Margeta/sustav-valter/internal/dctx/state"
	"github.com/Eris-Margeta/sustav-valter/internal/dctx/types"
)

type ChangeType int

const (
	ChangeAdded ChangeType = iota
	ChangeRemoved
	ChangeModified
)

type DiffEntry struct {
	Type         ChangeType
	Node         *types.Node
	RelativePath string
}

type DiffReport struct {
	Entries []DiffEntry
}

func CompareTrees(oldRoot, newRoot *types.Node, stateFilePath string) (*DiffReport, error) {
	report := &DiffReport{Entries: []DiffEntry{}}
	if oldRoot == nil && newRoot != nil {
		addAllRecursive(newRoot, report)
		return report, nil
	}
	if err := compareNodesRecursive(oldRoot, newRoot, report, stateFilePath); err != nil {
		return nil, err
	}
	return report, nil
}

func addAllRecursive(node *types.Node, report *DiffReport) {
	report.Entries = append(report.Entries, DiffEntry{
		Type: ChangeAdded, Node: node, RelativePath: node.RelativePath,
	})
	for _, child := range node.Children {
		addAllRecursive(child, report)
	}
}

func findChild(node *types.Node, relPath string) *types.Node {
	for _, child := range node.Children {
		if child.RelativePath == relPath { return child }
	}
	return nil
}

func compareNodesRecursive(oldNode, newNode *types.Node, report *DiffReport, statePath string) error {
	for _, newChild := range newNode.Children {
		oldChild := findChild(oldNode, newChild.RelativePath)
		if oldChild == nil {
			report.Entries = append(report.Entries, DiffEntry{
				Type: ChangeAdded, Node: newChild, RelativePath: newChild.RelativePath,
			})
			if newChild.Type == types.NodeTypeDirectory { addAllRecursive(newChild, report) }
		} else {
			isModified := false
			if newChild.Type != oldChild.Type {
				isModified = true
			} else if newChild.Type == types.NodeTypeFile {
				if newChild.ContentSize != oldChild.ContentSize {
					isModified = true
				} else if !newChild.LastModified.Equal(oldChild.LastModified) {
					identical, err := verifyContentIdentical(newChild, oldChild, statePath)
					if err != nil { return fmt.Errorf("deep check failed: %w", err) }
					if !identical { isModified = true }
				}
			}
			if isModified {
				report.Entries = append(report.Entries, DiffEntry{
					Type: ChangeModified, Node: newChild, RelativePath: newChild.RelativePath,
				})
			}
			if newChild.Type == types.NodeTypeDirectory && oldChild.Type == types.NodeTypeDirectory {
				if err := compareNodesRecursive(oldChild, newChild, report, statePath); err != nil { return err }
			}
		}
	}
	for _, oldChild := range oldNode.Children {
		newChild := findChild(newNode, oldChild.RelativePath)
		if newChild == nil {
			report.Entries = append(report.Entries, DiffEntry{
				Type: ChangeRemoved, Node: oldChild, RelativePath: oldChild.RelativePath,
			})
		}
	}
	return nil
}

func verifyContentIdentical(newNode, oldNode *types.Node, statePath string) (bool, error) {
	newContent, err := os.ReadFile(newNode.GetDiskPath())
	if err != nil { return false, nil }
	oldContent, err := state.ReadFileContentFromState(statePath, oldNode)
	if err != nil { return false, nil }
	return bytes.Equal(newContent, oldContent), nil
}
