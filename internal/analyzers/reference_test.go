package analyzers

import (
	"reflect"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/parser"
	"github.com/ryotasato0627/musubi/internal/core/resolver"
)

// ref は SKILL r/<skill> の SKILL.md の line 行目にある、分類 class のリンクを作る。
func ref(skill string, line int, class resolver.Class, target string) index.Reference {
	return index.Reference{
		SkillID: "r/" + skill, File: "r/" + skill + "/SKILL.md", Dest: "x", Pos: parser.Pos{Line: line, Column: 1},
		Target: resolver.Result{Class: class, Skill: target},
	}
}

// W004: 他の SKILL への参照は file-ref エッジになる。相手は ID で持ち、ToName は相手の name（ディレクトリ名ではない）。
// 同じ SKILL の組は最初の参照の位置で 1 本にまとめ、FromID・相手の ID の昇順に並べる。
func TestW004_References_FileRefEdges(t *testing.T) {
	idx := &index.Index{
		Root:   "r",
		Skills: []index.Skill{{ID: "r/a", Name: "a"}, {ID: "r/b", Name: "b"}, {ID: "r/c", Name: "c-name"}},
		References: []index.Reference{
			ref("a", 1, resolver.ClassOtherSkill, "c"),
			ref("a", 2, resolver.ClassOtherSkill, "b"),
			ref("a", 3, resolver.ClassOtherSkill, "c"),
			ref("a", 4, resolver.ClassNoSkill, ""),
			ref("b", 1, resolver.ClassOtherSkill, "a"),
		},
	}
	edge := func(from, to, name string, line int) index.Edge {
		return index.Edge{FromID: "r/" + from, ToName: name, ToIDs: []string{"r/" + to}, Kind: index.EdgeFileRef,
			Origin: index.OriginInferred, Resolution: index.ResolutionResolved,
			Location: &index.Location{File: "r/" + from + "/SKILL.md", Line: line, Column: 1}}
	}
	got := References(idx)
	want := []index.Edge{edge("a", "b", "b", 2), edge("a", "c", "c-name", 1), edge("b", "a", "a", 1)}
	if !reflect.DeepEqual(got.Edges, want) {
		t.Errorf("Edges =\n%+v\nwant\n%+v", got.Edges, want)
	}
	if n := len(got.Crossings); n != 5 {
		t.Errorf("Crossings = %d, want 5 (one per reference)", n)
	}
	if c := got.Crossings[0]; c.ToID != "r/c" || c.ToName != "c-name" {
		t.Errorf("Crossings[0] = %+v, want ToID r/c and ToName c-name", c)
	}
}
