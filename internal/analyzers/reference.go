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
	// Chains は SKILL ファイルから 2 段以上の .md（W002 の元）。SKILL の昇順、同じ SKILL では SKILL ファイルからの
	// 段数の昇順、同じ段数では最短の経路で見つかった順。
	Chains []Chain
	// Unreferenced は、調べたどのリンクからも参照されていない references/ のファイル（I002 の元）。idx.ReferenceFiles と同じ順。
	Unreferenced []index.ReferenceFile
}

// Chain は SKILL ファイルから最短で 2 段以上のリンクをたどって届く .md 1 つ。
type Chain struct {
	SkillID string
	// File は届いた .md（探索ルートを含む、/ 区切り）。
	File string
	// Depth は SKILL ファイルからの最短の段数（2 以上）。
	Depth int
	// Via は最短の経路で File に最初に届くリンク（W002 の位置）。
	Via index.Reference
	// Path は SKILL ファイルから File までの最短の経路（両端を含む）。
	Path []string
}

// References は ReferenceAnalyzer（design.md 1 章）。Path Resolver の分類から、自分の SKILL の外を指す参照
// （他 SKILL・どの SKILL でもないリポジトリ内のパス・リポジトリ外・絶対パス。requirements.md 7 章の W004）を取り出し、
// 他の SKILL への参照を file-ref エッジにする。リンク先の存在は問わない（無ければ E007 が別に出る）。
func References(idx *index.Index) ReferenceResult {
	names := make(map[string]string, len(idx.Skills))
	for _, s := range idx.Skills {
		names[s.ID] = s.Name
	}
	res := ReferenceResult{Crossings: []Crossing{}, Edges: []index.Edge{}, Chains: chains(idx), Unreferenced: unreferenced(idx)}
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

// chains は SKILL ごとに、SKILL ファイルから Documents（読んだ .md）だけを通って幅優先でたどり、最短の段数が 2 以上の
// .md を返す（requirements.md 7 章の W002）。SKILL ファイルが直接リンクする .md は、他の .md からもリンクされていても 1 段とする。
func chains(idx *index.Index) []Chain {
	docs := map[string]bool{}
	var starts []index.Document // SKILL ごとの最初の Document（SKILL ファイル）
	for _, d := range idx.Documents {
		docs[d.File] = true
		if len(starts) == 0 || starts[len(starts)-1].SkillID != d.SkillID {
			starts = append(starts, d)
		}
	}
	links := map[string][]index.Reference{} // リンクを書いたファイル → 書かれた順のリンク
	for _, r := range idx.References {
		links[r.File] = append(links[r.File], r)
	}
	cs := []Chain{}
	for _, start := range starts {
		depth := map[string]int{start.File: 0}
		parent := map[string]string{}
		queue := []string{start.File}
		for len(queue) > 0 {
			file := queue[0]
			queue = queue[1:]
			for _, r := range links[file] {
				next := r.Target.Path
				if r.Target.Class != resolver.ClassSelf || !docs[next] {
					continue
				}
				if _, seen := depth[next]; seen {
					continue
				}
				depth[next] = depth[file] + 1
				parent[next] = file
				queue = append(queue, next)
				if depth[next] >= 2 {
					cs = append(cs, Chain{SkillID: start.SkillID, File: next, Depth: depth[next], Via: r, Path: route(parent, start.File, next)})
				}
			}
		}
	}
	return cs
}

// route は parent をさかのぼり、from から to までの経路を返す。
func route(parent map[string]string, from, to string) []string {
	p := []string{to}
	for f := to; f != from; {
		f = parent[f]
		p = append(p, f)
	}
	slices.Reverse(p)
	return p
}

// unreferenced は idx.ReferenceFiles のうち、idx.References のどのリンク（他の SKILL からのものを含む）からも
// 参照されていないものを返す（requirements.md 7 章の I002）。存在するディレクトリへのリンクがあれば、その中のファイルは
// すべて参照されているとみなす。リンク先が存在しない（大文字小文字だけが違うものを含む）リンクは参照とみなさない。
func unreferenced(idx *index.Index) []index.ReferenceFile {
	targets := map[string]bool{}
	for _, r := range idx.References {
		if r.Target.Exists {
			targets[r.Target.Path] = true
		}
	}
	out := []index.ReferenceFile{}
	for _, f := range idx.ReferenceFiles {
		if !referenced(targets, f.File) {
			out = append(out, f)
		}
	}
	return out
}

// referenced は file 自身か、その祖先のディレクトリが targets に入っていることを表す。
func referenced(targets map[string]bool, file string) bool {
	for p := file; ; {
		if targets[p] {
			return true
		}
		parent := path.Dir(p)
		if parent == p || parent == "." {
			return false
		}
		p = parent
	}
}
