package rules

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/ryotasato0627/musubi/internal/analyzers"
	"github.com/ryotasato0627/musubi/internal/core/index"
)

// Finding はルールが見つけた違反 1 件。ルール ID と重大度は枠組みが付けるので、ルールは持たない
// （重大度の上書きを Rules 層で一括して効かせるため。NFR-07）。
type Finding struct {
	SkillID  string
	Message  string
	Location *index.Location
	Related  []index.Location
	Fixable  bool
}

// Rule は検証ルール 1 つ（requirements.md 7 章）。1 ルール 1 ファイルで定義し、init で register する。
type Rule struct {
	ID       string         // "W006" など
	Severity index.Severity // 既定の重大度
	Check    func(in Input) []Finding
}

// Input は各ルールに渡す値。索引・解析結果・設定をまとめたもので、解析は Rules の入口で 1 回だけ行い、
// 個々のルールは解析を呼ばない（design.md 1 章）。
type Input struct {
	Index    *index.Index
	Analysis analyzers.Result
	Options  Options
}

// Options は設定（.musubi/config.toml）のうち検証ルールが使う値。CLI が設定から組み立てて渡す
// （design.md 7 章）。ゼロ値は設定ファイルが無いときと同じ結果になる。
type Options struct {
	// ExtraKeys は [frontmatter].extra_keys。プロファイルの許可キーに足すキー（W003、ADR-0027）。
	ExtraKeys []string
}

var registry = map[string]Rule{}

// register はルールを登録する。同じ ID の二重登録と、欠けた定義は起動時に panic で知らせる。
func register(r Rule) {
	if r.ID == "" || r.Severity == "" || r.Check == nil {
		panic(fmt.Sprintf("rules: incomplete rule %q", r.ID))
	}
	if _, dup := registry[r.ID]; dup {
		panic(fmt.Sprintf("rules: duplicate rule %q", r.ID))
	}
	registry[r.ID] = r
}

// All は登録済みのルールを ID の昇順で返す。
func All() []Rule {
	rs := make([]Rule, 0, len(registry))
	for _, r := range registry {
		rs = append(rs, r)
	}
	slices.SortFunc(rs, func(a, b Rule) int { return cmp.Compare(a.ID, b.ID) })
	return rs
}

// Snapshot は登録済みのすべてのルールを opts のもとで idx に適用し、確定した IndexSnapshot を返す。
func Snapshot(idx *index.Index, opts Options) index.IndexSnapshot {
	return snapshot(idx, All(), opts)
}

func snapshot(idx *index.Index, rs []Rule, opts Options) index.IndexSnapshot {
	in := Input{Index: idx, Analysis: analyzers.Analyze(idx), Options: opts}
	skills := slices.Clone(idx.Skills)
	if skills == nil {
		skills = []index.Skill{}
	}
	return index.IndexSnapshot{
		SchemaVersion: index.SchemaVersion,
		Skills:        skills,
		Edges:         in.Analysis.References.Edges,
		Diagnostics:   run(in, rs),
	}
}

// run はルールを適用し、診断を決定的な順に並べて返す（NFR-05）。
func run(in Input, rs []Rule) []index.Diagnostic {
	diags := []index.Diagnostic{}
	for _, r := range rs {
		for _, f := range r.Check(in) {
			diags = append(diags, index.Diagnostic{
				RuleID:   r.ID,
				Severity: r.Severity,
				SkillID:  f.SkillID,
				Message:  f.Message,
				Location: f.Location,
				Related:  f.Related,
				Fixable:  f.Fixable,
			})
		}
	}
	slices.SortStableFunc(diags, compareDiagnostics)
	return diags
}

// compareDiagnostics は重大度（error → warn → info）、ルール ID、位置、SKILL、メッセージの順に比べる。
func compareDiagnostics(a, b index.Diagnostic) int {
	return cmp.Or(
		cmp.Compare(severityRank(a.Severity), severityRank(b.Severity)),
		cmp.Compare(a.RuleID, b.RuleID),
		compareLocations(a.Location, b.Location),
		cmp.Compare(a.SkillID, b.SkillID),
		cmp.Compare(a.Message, b.Message),
	)
}

func severityRank(s index.Severity) int {
	switch s {
	case index.SeverityError:
		return 0
	case index.SeverityWarn:
		return 1
	case index.SeverityInfo:
		return 2
	default:
		return 3
	}
}

// compareLocations は位置を比べる。位置の無いものを先にする。
func compareLocations(a, b *index.Location) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return cmp.Or(
		cmp.Compare(a.File, b.File),
		cmp.Compare(a.Line, b.Line),
		cmp.Compare(a.Column, b.Column),
	)
}
