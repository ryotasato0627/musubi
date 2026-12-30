package rules

import (
	"reflect"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

func fixed(fs ...Finding) func(*index.Index, Options) []Finding {
	return func(*index.Index, Options) []Finding { return fs }
}

// 診断は、ルールの登録順やルールが返す順によらず、決定的な順に並ぶ（NFR-05）。
func TestF04_Run_DeterministicOrder(t *testing.T) {
	loc := func(file string, line int) *index.Location { return &index.Location{File: file, Line: line} }
	rs := []Rule{
		{ID: "W002", Severity: index.SeverityWarn, Check: fixed(
			Finding{SkillID: "s/b", Message: "m", Location: loc("b.md", 1)},
			Finding{SkillID: "s/a", Message: "m", Location: loc("a.md", 9)},
			Finding{SkillID: "s/a", Message: "m", Location: loc("a.md", 2)},
		)},
		{ID: "I001", Severity: index.SeverityInfo, Check: fixed(Finding{Message: "i"})},
		{ID: "W001", Severity: index.SeverityWarn, Check: fixed(Finding{Message: "no location"})},
		{ID: "E003", Severity: index.SeverityError, Check: fixed(Finding{SkillID: "s/z", Message: "e"})},
	}
	want := []index.Diagnostic{
		{RuleID: "E003", Severity: index.SeverityError, SkillID: "s/z", Message: "e"},
		{RuleID: "W001", Severity: index.SeverityWarn, Message: "no location"},
		{RuleID: "W002", Severity: index.SeverityWarn, SkillID: "s/a", Message: "m", Location: loc("a.md", 2)},
		{RuleID: "W002", Severity: index.SeverityWarn, SkillID: "s/a", Message: "m", Location: loc("a.md", 9)},
		{RuleID: "W002", Severity: index.SeverityWarn, SkillID: "s/b", Message: "m", Location: loc("b.md", 1)},
		{RuleID: "I001", Severity: index.SeverityInfo, Message: "i"},
	}
	for _, order := range [][]int{{0, 1, 2, 3}, {3, 2, 1, 0}, {1, 3, 0, 2}} {
		var shuffled []Rule
		for _, i := range order {
			shuffled = append(shuffled, rs[i])
		}
		if got := run(&index.Index{}, shuffled, Options{}); !reflect.DeepEqual(got, want) {
			t.Errorf("order %v: run =\n%+v\nwant\n%+v", order, got, want)
		}
	}
}

func TestF04_Snapshot_NoDiagnostics(t *testing.T) {
	skills := []index.Skill{{ID: "r/a", Name: "a", Dir: "r/a", Root: "r"}}
	got := snapshot(&index.Index{Root: "r", Skills: skills}, []Rule{{ID: "W001", Severity: index.SeverityWarn, Check: fixed()}}, Options{})
	want := index.IndexSnapshot{SchemaVersion: index.SchemaVersion, Skills: skills, Edges: []index.Edge{}, Diagnostics: []index.Diagnostic{}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("snapshot = %+v, want %+v", got, want)
	}
}

func TestF04_All_SortedByID(t *testing.T) {
	rs := All()
	if len(rs) == 0 {
		t.Fatal("no rules registered")
	}
	for i := 1; i < len(rs); i++ {
		if rs[i-1].ID >= rs[i].ID {
			t.Errorf("All() not sorted: %q before %q", rs[i-1].ID, rs[i].ID)
		}
	}
}

func TestF04_Register_RejectsDuplicateAndIncomplete(t *testing.T) {
	for name, r := range map[string]Rule{
		"duplicate":   {ID: "W006", Severity: index.SeverityWarn, Check: fixed()},
		"no severity": {ID: "X999", Check: fixed()},
		"no check":    {ID: "X998", Severity: index.SeverityWarn},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("register did not panic")
				}
			}()
			register(r)
		})
	}
}
