package internal

import (
	"symbolic-execution-course/internal/memory"
	"symbolic-execution-course/internal/symbolic"

	"golang.org/x/tools/go/ssa"
)

type Interpreter struct {
	CallStack        []CallStackFrame
	Analyser         *Analyser
	PathCondition    symbolic.SymbolicExpression
	Heap             memory.Memory
	currentBlock     *ssa.BasicBlock
	instrIndex       int
	loopCounters     map[string]int
	maxLoopUnroll    int
	visitedBlocks    map[string]bool
	prevBlock        *ssa.BasicBlock
	blockVisitCount  map[string]int
	maxCallDepth     int
	currentCallDepth int
	visitedFunctions map[string]bool
	executionSteps   int
}

type CallStackFrame struct {
	Function      *ssa.Function
	LocalMemory   map[string]symbolic.SymbolicExpression
	ReturnValue   symbolic.SymbolicExpression
	ReturnToBlock *ssa.BasicBlock
	ReturnToIndex int
	ReturnVarName string
}
