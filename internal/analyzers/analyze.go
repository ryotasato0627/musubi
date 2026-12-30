package analyzers

import "github.com/ryotasato0627/musubi/internal/core/index"

// Result はすべての Analyzer の結果。Rules の入口で 1 回だけ作り、IndexSnapshot のエッジと各ルールの両方に使う
// （design.md 1 章）。
type Result struct {
	// References は ReferenceAnalyzer の結果。
	References ReferenceResult
}

// Analyze は idx にすべての解析を行う（design.md 1 章の Analyzers）。診断は作らない。
func Analyze(idx *index.Index) Result {
	return Result{References: References(idx)}
}
