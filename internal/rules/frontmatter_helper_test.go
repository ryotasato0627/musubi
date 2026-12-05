package rules

import (
	"github.com/ryotasato0627/musubi/internal/core/index"
)

// fixtureRoot は testdata/<name>/.claude/skills を / 区切りで返す（診断の位置と比べるため）。
func fixtureRoot(name string) string {
	return "../../testdata/" + name + "/.claude/skills"
}

// diagnosticsOf は idx に全ルールを適用し、ruleID の診断だけを返す。
func diagnosticsOf(idx *index.Index, ruleID string) []index.Diagnostic {
	var ds []index.Diagnostic
	for _, d := range Snapshot(idx).Diagnostics {
		if d.RuleID == ruleID {
			ds = append(ds, d)
		}
	}
	return ds
}
