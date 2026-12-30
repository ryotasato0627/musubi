package rules

import (
	"fmt"
	"strings"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// W002: 参照が連鎖している（SKILL.md → a.md → b.md のように 2 段以上）（requirements.md 7 章）。
// 段数は SKILL.md からの最短で数え、2 段以上の .md ごとに 1 件、最短の経路でそこに最初に届くリンクの位置に出す。
func init() {
	register(Rule{ID: "W002", Severity: index.SeverityWarn, Check: checkW002})
}

func checkW002(in Input) []Finding {
	var fs []Finding
	for _, c := range in.Analysis.References.Chains {
		names := make([]string, len(c.Path))
		for i, p := range c.Path {
			names[i] = strings.TrimPrefix(p, c.SkillID+"/")
		}
		fs = append(fs, Finding{
			SkillID:  c.SkillID,
			Message:  fmt.Sprintf("参照が %d 段連鎖しています（%s）。%s から直接リンクしてください", c.Depth, strings.Join(names, " → "), names[0]),
			Location: at(c.Via.File, c.Via.Pos),
		})
	}
	return fs
}
