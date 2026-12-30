package analyzers

import (
	"cmp"
	"path"
	"slices"

	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/resolver"
)

// Crossing は SKILL の境界を越える参照 1 つ（W004 の元）。
type Crossing struct {
	index.Reference
	// ToID と ToName は、他の SKILL の中を指すとき（resolver.ClassOtherSkill）の相手の SKILL の ID と name。
	// それ以外は空。
	ToID   string
	ToName string
}

// ReferenceResult は ReferenceAnalyzer の結果。
type ReferenceResult struct {
	// Crossings は SKILL の境界を越える参照。idx.References と同じ順（SkillID の昇順、同じ SKILL では書かれた順）。
	Crossings []Crossing
	// Edges は他の SKILL のファイルへの参照から作る file-ref エッジ。同じ SKILL の組は 1 本にまとめ、
	// 位置は最初に書かれた参照にする。FromID・相手の ID の昇順。
	Edges []index.Edge
}

// References は ReferenceAnalyzer（design.md 1 章）。Path Resolver の分類から、自分の SKILL の外を指す参照
// （他 SKILL・どの SKILL でもないリポジトリ内のパス・リポジトリ外・絶対パス。requirements.md 7 章の W004）を取り出し、
// 他の SKILL への参照を file-ref エッジにする。リンク先の存在は問わない（無ければ E007 が別に出る）。
func References(idx *index.Index) ReferenceResult {
	names := make(map[string]string, len(idx.Skills))
	for _, s := range idx.Skills {
		names[s.ID] = s.Name
	}
	res := ReferenceResult{Crossings: []Crossing{}, Edges: []index.Edge{}}
	seen := map[[2]string]bool{}
	for _, r := range idx.References {
		if !crosses(r.Target.Class) {
			continue
		}
		c := Crossing{Reference: r}
		if r.Target.Class == resolver.ClassOtherSkill {
			c.ToID = path.Join(idx.Root, r.Target.Skill)
			c.ToName = names[c.ToID]
			if key := [2]string{r.SkillID, c.ToID}; !seen[key] {
				seen[key] = true
				res.Edges = append(res.Edges, index.Edge{
					FromID:     r.SkillID,
					ToName:     c.ToName,
					ToIDs:      []string{c.ToID},
					Kind:       index.EdgeFileRef,
					Origin:     index.OriginInferred,
					Resolution: index.ResolutionResolved,
					Location:   &index.Location{File: r.File, Line: r.Pos.Line, Column: r.Pos.Column},
				})
			}
		}
		res.Crossings = append(res.Crossings, c)
	}
	slices.SortStableFunc(res.Edges, func(a, b index.Edge) int {
		return cmp.Or(cmp.Compare(a.FromID, b.FromID), cmp.Compare(a.ToIDs[0], b.ToIDs[0]))
	})
	return res
}

// crosses は、その分類の参照が自分の SKILL の外を指すことを表す。外部 URL とページ内アンカーはファイル参照ではない。
func crosses(c resolver.Class) bool {
	switch c {
	case resolver.ClassOtherSkill, resolver.ClassNoSkill, resolver.ClassInRepo, resolver.ClassOutsideRepo, resolver.ClassAbsolute:
		return true
	default:
		return false
	}
}
