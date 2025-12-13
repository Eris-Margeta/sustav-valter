package walker

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Eris-Margeta/sustav-valter/internal/dctx/ignore"
	"github.com/Eris-Margeta/sustav-valter/internal/dctx/types"
)

func WalkDirectory(targetDirPath string, rules []types.IgnoreRule) (*types.Node, error) {
	info, err := os.Stat(targetDirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat root dir: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("target path is not a directory")
	}

	rootNode := &types.Node{
		Type:         types.NodeTypeDirectory,
		RelativePath: "",
		LastModified: info.ModTime(),
	}
	absPath, _ := filepath.Abs(targetDirPath)
	rootNode.SetDiskPath(absPath)

	if err := walkRecursive(rootNode, absPath, "", rules); err != nil {
		return nil, err
	}

	return rootNode, nil
}

func walkRecursive(parentNode *types.Node, currentAbsPath string, currentRelativePath string, rules []types.IgnoreRule) error {
	entries, err := os.ReadDir(currentAbsPath)
	if err != nil {
		return fmt.Errorf("failed to read dir %s: %w", currentAbsPath, err)
	}

	for _, entry := range entries {
		name := entry.Name()
		childAbsPath := filepath.Join(currentAbsPath, name)
		
		var childRelPath string
		if currentRelativePath == "" {
			childRelPath = name
		} else {
			childRelPath = filepath.Join(currentRelativePath, name)
		}

		isDir := entry.IsDir()

		if ignore.ShouldIgnoreItem(childRelPath, name, isDir, rules) {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		childNode := &types.Node{
			RelativePath: childRelPath,
			LastModified: info.ModTime(),
		}
		childNode.SetDiskPath(childAbsPath)

		if isDir {
			childNode.Type = types.NodeTypeDirectory
			if err := walkRecursive(childNode, childAbsPath, childRelPath, rules); err != nil {
				return err
			}
		} else {
			childNode.Type = types.NodeTypeFile
			childNode.ContentSize = info.Size()
		}

		parentNode.Children = append(parentNode.Children, childNode)
	}
	return nil
}
