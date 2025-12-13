package formatter

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/Eris-Margeta/sustav-valter/internal/dctx/diff"
	"github.com/Eris-Margeta/sustav-valter/internal/dctx/types"
)

const (
	VersionHeaderPrefix = "[VALTER_SNAPSHOT_"
	VersionHeaderSuffix = "]"
	DiffHeaderPrefix    = "[VALTER_DIFF_V1]"
)

func GenerateLLMContext(outputPath string, root *types.Node, version string) error {
	file, err := os.Create(outputPath)
	if err != nil { return err }
	defer func() { _ = file.Close() }()
	w := bufio.NewWriter(file)

	fmt.Fprintf(w, "%s%s%s\n\n", VersionHeaderPrefix, version, VersionHeaderSuffix)
	fmt.Fprintln(w, "<UPUTE_ZA_SUSTAV>")
	fmt.Fprintln(w, "1. Manifest: Ispod se nalazi 'DIRECTORY_TREE' sa popisom svih datoteka.")
	fmt.Fprintln(w, "2. Sadržaj: Koristi ID datoteke za pronalazak njenog sadržaja između tagova.")
	fmt.Fprintln(w, "</UPUTE_ZA_SUSTAV>\n")

	fmt.Fprintln(w, "<DIRECTORY_TREE>")
	idCounter := 1
	writeManifestRecursive(w, root, 0, &idCounter)
	fmt.Fprintln(w, "</DIRECTORY_TREE>")

	if err := writeContentRecursive(w, root); err != nil { return err }
	return w.Flush()
}

func GenerateDiff(outputPath string, report *diff.DiffReport, newRoot *types.Node, oldVersion, newVersion string) error {
	file, err := os.Create(outputPath)
	if err != nil { return err }
	defer func() { _ = file.Close() }()
	w := bufio.NewWriter(file)

	fmt.Fprintln(w, DiffHeaderPrefix)
	fmt.Fprintf(w, "Promjena verzije: %s -> %s\n\n", oldVersion, newVersion)

	fmt.Fprintln(w, "<SAZETAK_PROMJENA>")
	for _, entry := range report.Entries {
		typeStr := "NEPOZNATO"
		switch entry.Type {
		case diff.ChangeAdded: typeStr = "NOVO"
		case diff.ChangeRemoved: typeStr = "OBRISANO"
		case diff.ChangeModified: typeStr = "IZMJENA"
		}
		fmt.Fprintf(w, "[%s] %s\n", typeStr, entry.RelativePath)
	}
	fmt.Fprintln(w, "</SAZETAK_PROMJENA>\n")

	for _, entry := range report.Entries {
		if entry.Type == diff.ChangeRemoved || entry.Node.Type == types.NodeTypeDirectory { continue }
		if entry.Node.GeneratedID == "" { continue }
		if err := writeFileBlock(w, entry.Node); err != nil { return err }
	}
	return w.Flush()
}

func writeManifestRecursive(w *bufio.Writer, node *types.Node, indent int, idCounter *int) {
	indentStr := strings.Repeat("  ", indent)
	if node.Type == types.NodeTypeDirectory {
		if indent == 0 { node.GeneratedID = "ROOT" } else {
			node.GeneratedID = fmt.Sprintf("D%03d", *idCounter)
			*idCounter++
		}
		fmt.Fprintf(w, "%s[D] %s (ID:%s, MOD:%d)\n", indentStr, node.RelativePath, node.GeneratedID, node.LastModified.Unix())
		for _, child := range node.Children {
			writeManifestRecursive(w, child, indent+1, idCounter)
		}
	} else {
		node.GeneratedID = fmt.Sprintf("F%03d", *idCounter)
		*idCounter++
		binaryHint := ""
		if isLikelyBinary(node.RelativePath, nil) { binaryHint = ", CONTENT:BINARY_HINT" }
		fmt.Fprintf(w, "%s[F] %s (ID:%s, MOD:%d, SIZE:%d%s)\n", indentStr, node.RelativePath, node.GeneratedID, node.LastModified.Unix(), node.ContentSize, binaryHint)
	}
}

func writeContentRecursive(w *bufio.Writer, node *types.Node) error {
	if node.Type == types.NodeTypeFile { return writeFileBlock(w, node) }
	for _, child := range node.Children {
		if err := writeContentRecursive(w, child); err != nil { return err }
	}
	return nil
}

func writeFileBlock(w *bufio.Writer, node *types.Node) error {
	if node.ContentSize == 0 { return nil }
	content, err := os.ReadFile(node.GetDiskPath())
	if err != nil { return fmt.Errorf("failed to read file %s: %w", node.RelativePath, err) }

	fmt.Fprintf(w, "\n<FILE_CONTENT_START ID=\"%s\" PATH=\"%s\">\n", node.GeneratedID, node.RelativePath)
	if isLikelyBinary(node.RelativePath, content) {
		fmt.Fprintf(w, "[BINARNI SADRŽAJ - Veličina: %d bytes]\n", node.ContentSize)
	} else {
		w.Write(content)
		if len(content) > 0 && content[len(content)-1] != '\n' { w.WriteByte('\n') }
	}
	fmt.Fprintf(w, "</FILE_CONTENT_END ID=\"%s\">\n", node.GeneratedID)
	return nil
}

func isLikelyBinary(path string, content []byte) bool {
	ext := strings.ToLower(filepath.Ext(path))
	binaryExts := []string{".png", ".jpg", ".pdf", ".zip", ".exe", ".dll", ".so", ".gob", ".bin"}
	for _, e := range binaryExts { if ext == e { return true } }
	if content != nil && len(content) > 0 {
		limit := 512
		if len(content) < limit { limit = len(content) }
		for i := 0; i < limit; i++ { if content[i] == 0 { return true } }
		if !utf8.Valid(content[:limit]) { return true }
	}
	return false
}
