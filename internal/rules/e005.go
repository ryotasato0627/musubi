package rules

import (
	"fmt"
	"strings"

	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/parser"
)

// E005: name の重複（requirements.md 7 章、design.md 4.1）。同じ name の SKILL のまとまりごとに 1 件。
// 主な位置は ID が最小の SKILL の name、他の SKILL の name は関連位置にする（NFR-05）。
func init() {
	register(Rule{ID: "E005", Severity: index.SeverityError, Check: checkE005})
}

func checkE005(idx *index.Index, _ Options) []Finding {
	groups := map[string][]index.Frontmatter{}
	var order []string
	// Frontmatters は SkillID の昇順なので、各まとまりの先頭が ID の最小になる。
	for _, fm := range idx.Frontmatters {
		v := fm.Fields.Name
		if fm.Err != nil || v == nil || v.Kind != parser.KindString || v.Text == "" {
			continue
		}
		if _, ok := groups[v.Text]; !ok {
			order = append(order, v.Text)
		}
		groups[v.Text] = append(groups[v.Text], fm)
	}
	var fs []Finding
	for _, name := range order {
		g := groups[name]
		if len(g) < 2 {
			continue
		}
		ids := make([]string, 0, len(g))
		related := make([]index.Location, 0, len(g)-1)
		for i, fm := range g {
			ids = append(ids, fm.SkillID)
			if i > 0 {
				related = append(related, *at(fm.File, fm.Fields.Name.Pos))
			}
		}
		fs = append(fs, Finding{
			SkillID:  g[0].SkillID,
			Message:  fmt.Sprintf("name %q が %d 個の SKILL で重複しています（%s）", name, len(g), strings.Join(ids, ", ")),
			Location: at(g[0].File, g[0].Fields.Name.Pos),
			Related:  related,
		})
	}
	return fs
}
