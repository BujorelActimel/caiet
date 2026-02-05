package editor

// Operation represents a single undoable edit operation.
type Operation struct {
	// Type of operation
	Type OpType

	// Position where the operation occurred (byte offset)
	Offset int

	// Text that was inserted or deleted
	Text string

	// Cursor position before the operation
	CursorBefore Position

	// Cursor position after the operation
	CursorAfter Position
}

// OpType represents the type of operation.
type OpType int

const (
	OpInsert OpType = iota
	OpDelete
)

// UndoStack manages undo/redo operations.
type UndoStack struct {
	undoStack []*Operation
	redoStack []*Operation
	maxSize   int
}

// NewUndoStack creates a new undo stack.
func NewUndoStack() *UndoStack {
	return &UndoStack{
		undoStack: make([]*Operation, 0, 100),
		redoStack: make([]*Operation, 0, 100),
		maxSize:   1000,
	}
}

// Push adds an operation to the undo stack.
// Clears the redo stack since we've branched from the timeline.
func (u *UndoStack) Push(op *Operation) {
	u.undoStack = append(u.undoStack, op)

	// Limit stack size
	if len(u.undoStack) > u.maxSize {
		u.undoStack = u.undoStack[len(u.undoStack)-u.maxSize:]
	}

	// Clear redo stack
	u.redoStack = u.redoStack[:0]
}

// Undo pops an operation from the undo stack and returns it.
// Returns nil if there's nothing to undo.
func (u *UndoStack) Undo() *Operation {
	if len(u.undoStack) == 0 {
		return nil
	}

	op := u.undoStack[len(u.undoStack)-1]
	u.undoStack = u.undoStack[:len(u.undoStack)-1]
	u.redoStack = append(u.redoStack, op)

	return op
}

// Redo pops an operation from the redo stack and returns it.
// Returns nil if there's nothing to redo.
func (u *UndoStack) Redo() *Operation {
	if len(u.redoStack) == 0 {
		return nil
	}

	op := u.redoStack[len(u.redoStack)-1]
	u.redoStack = u.redoStack[:len(u.redoStack)-1]
	u.undoStack = append(u.undoStack, op)

	return op
}

// CanUndo returns true if there are operations to undo.
func (u *UndoStack) CanUndo() bool {
	return len(u.undoStack) > 0
}

// CanRedo returns true if there are operations to redo.
func (u *UndoStack) CanRedo() bool {
	return len(u.redoStack) > 0
}

// Clear removes all operations from both stacks.
func (u *UndoStack) Clear() {
	u.undoStack = u.undoStack[:0]
	u.redoStack = u.redoStack[:0]
}
