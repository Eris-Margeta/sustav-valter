package state

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"io"
	"os"

	"github.com/Eris-Margeta/sustav-valter/internal/dctx/types"
)

const MagicSignature = "VALTERV1" // Promijenjen potpis za Valtera

func SaveState(outputPath string, root *types.Node) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create state file: %w", err)
	}
	defer func() { _ = file.Close() }()

	writer := bufio.NewWriter(file)
	if _, err := writer.WriteString(MagicSignature); err != nil { return err }

	var dataBuffer bytes.Buffer
	if err := collectDataRecursive(root, &dataBuffer); err != nil { return err }

	var treeBuffer bytes.Buffer
	enc := gob.NewEncoder(&treeBuffer)
	if err := enc.Encode(root); err != nil { return fmt.Errorf("failed to encode tree: %w", err) }

	treeSize := int64(treeBuffer.Len())
	if err := binary.Write(writer, binary.LittleEndian, treeSize); err != nil { return err }
	if _, err := writer.Write(treeBuffer.Bytes()); err != nil { return err }
	if _, err := writer.Write(dataBuffer.Bytes()); err != nil { return err }

	return writer.Flush()
}

func LoadState(inputPath string) (*types.Node, error) {
	file, err := os.Open(inputPath)
	if err != nil { return nil, err }
	defer func() { _ = file.Close() }()

	reader := bufio.NewReader(file)
	sig := make([]byte, len(MagicSignature))
	if _, err := io.ReadFull(reader, sig); err != nil { return nil, err }
	if string(sig) != MagicSignature { return nil, fmt.Errorf("neispravan potpis stanja (očekivan VALTERV1)") }

	var treeSize int64
	if err := binary.Read(reader, binary.LittleEndian, &treeSize); err != nil { return nil, err }

	treeReader := io.LimitReader(reader, treeSize)
	dec := gob.NewDecoder(treeReader)

	var root types.Node
	if err := dec.Decode(&root); err != nil { return nil, fmt.Errorf("failed to decode tree: %w", err) }

	return &root, nil
}

func ReadFileContentFromState(statePath string, node *types.Node) ([]byte, error) {
	file, err := os.Open(statePath)
	if err != nil { return nil, err }
	defer func() { _ = file.Close() }()

	if _, err := file.Seek(int64(len(MagicSignature)), 0); err != nil { return nil, err }
	var treeSize int64
	if err := binary.Read(file, binary.LittleEndian, &treeSize); err != nil { return nil, err }

	dataStartOffset := int64(len(MagicSignature)) + 8 + treeSize
	fileAbsOffset := dataStartOffset + node.ContentOffset

	if _, err := file.Seek(fileAbsOffset, 0); err != nil { return nil, err }

	buffer := make([]byte, node.ContentSize)
	if _, err := io.ReadFull(file, buffer); err != nil { return nil, err }

	return buffer, nil
}

func collectDataRecursive(node *types.Node, buf *bytes.Buffer) error {
	if node.Type == types.NodeTypeFile {
		node.ContentOffset = int64(buf.Len())
		content, err := os.ReadFile(node.GetDiskPath())
		if err != nil {
			node.ContentSize = 0
			return nil
		}
		node.ContentSize = int64(len(content))
		buf.Write(content)
	}
	for _, child := range node.Children {
		if err := collectDataRecursive(child, buf); err != nil { return err }
	}
	return nil
}
