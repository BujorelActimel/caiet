package fs

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// TreeNode represents a file or directory in the tree.
type TreeNode struct {
	Name     string
	Path     string
	IsDir    bool
	Children []*TreeNode
	Parent   *TreeNode
	Expanded bool
	Level    int
}

// Tree represents a file system tree rooted at a directory.
type Tree struct {
	Root     *TreeNode
	RootPath string
}

// NewTree creates a new file tree rooted at the given path.
func NewTree(rootPath string) (*Tree, error) {
	absPath, err := filepath.Abs(rootPath)
	if err != nil {
		return nil, err
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, err
	}

	if !info.IsDir() {
		absPath = filepath.Dir(absPath)
	}

	root := &TreeNode{
		Name:     filepath.Base(absPath),
		Path:     absPath,
		IsDir:    true,
		Expanded: true,
		Level:    0,
	}

	tree := &Tree{
		Root:     root,
		RootPath: absPath,
	}

	// Load initial children
	tree.loadChildren(root)

	return tree, nil
}

// loadChildren loads the immediate children of a directory node.
func (t *Tree) loadChildren(node *TreeNode) error {
	if !node.IsDir {
		return nil
	}

	entries, err := os.ReadDir(node.Path)
	if err != nil {
		return err
	}

	node.Children = nil

	// Separate directories and files
	var dirs, files []*TreeNode
	for _, entry := range entries {
		// Skip hidden files (starting with .)
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		child := &TreeNode{
			Name:   entry.Name(),
			Path:   filepath.Join(node.Path, entry.Name()),
			IsDir:  entry.IsDir(),
			Parent: node,
			Level:  node.Level + 1,
		}

		if entry.IsDir() {
			dirs = append(dirs, child)
		} else {
			files = append(files, child)
		}
	}

	// Sort directories and files alphabetically (case-insensitive)
	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].Name) < strings.ToLower(dirs[j].Name)
	})
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})

	// Directories first, then files
	node.Children = append(dirs, files...)

	return nil
}

// ToggleExpand toggles the expanded state of a directory node.
func (t *Tree) ToggleExpand(node *TreeNode) error {
	if !node.IsDir {
		return nil
	}

	node.Expanded = !node.Expanded

	// Load children if expanding and not yet loaded
	if node.Expanded && node.Children == nil {
		return t.loadChildren(node)
	}

	return nil
}

// Expand expands a directory node.
func (t *Tree) Expand(node *TreeNode) error {
	if !node.IsDir || node.Expanded {
		return nil
	}

	node.Expanded = true
	if node.Children == nil {
		return t.loadChildren(node)
	}
	return nil
}

// Collapse collapses a directory node.
func (t *Tree) Collapse(node *TreeNode) {
	if node.IsDir {
		node.Expanded = false
	}
}

// FlattenedEntry represents a node in the flattened tree view.
type FlattenedEntry struct {
	Node  *TreeNode
	Level int
}

// Flatten returns a flat list of visible nodes for rendering.
func (t *Tree) Flatten() []FlattenedEntry {
	var entries []FlattenedEntry
	t.flattenNode(t.Root, &entries)
	return entries
}

func (t *Tree) flattenNode(node *TreeNode, entries *[]FlattenedEntry) {
	*entries = append(*entries, FlattenedEntry{Node: node, Level: node.Level})

	if node.IsDir && node.Expanded {
		for _, child := range node.Children {
			t.flattenNode(child, entries)
		}
	}
}

// Refresh reloads the tree from disk.
func (t *Tree) Refresh() error {
	return t.loadChildren(t.Root)
}

// FindNode finds a node by path.
func (t *Tree) FindNode(path string) *TreeNode {
	return t.findNodeRecursive(t.Root, path)
}

func (t *Tree) findNodeRecursive(node *TreeNode, path string) *TreeNode {
	if node.Path == path {
		return node
	}

	if node.IsDir && node.Expanded {
		for _, child := range node.Children {
			if found := t.findNodeRecursive(child, path); found != nil {
				return found
			}
		}
	}

	return nil
}
