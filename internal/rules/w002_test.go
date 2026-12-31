package rules

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// W002: SKILL.md から最短で 2 段以上の .md ごとに 1 件、最短の経路でそこに最初に届くリンクの位置に出る（D16・D21）。
func TestW002_Chain(t *testing.T) {
	const s = ".claude/skills/a/"
	tests := []struct {
		name  string
		files map[string]string
		want  []string // 期待する診断の「ファイル:行:列 メッセージ」（ファイルは SKILL のディレクトリからの相対）
	}{
		{
			name:  "1 段は出ない（ディレクトリの深さは問わない）",
			files: map[string]string{s + "SKILL.md": "[x](references/sub/x.md)\n", s + "references/sub/x.md": "# x\n"},
		},
		{
			name: "SKILL.md が直接リンクするファイルは、他からリンクされていても出ない",
			files: map[string]string{
				s + "SKILL.md":        "[a](references/a.md) [b](references/b.md)\n",
				s + "references/a.md": "[b](b.md)\n",
				s + "references/b.md": "# b\n",
			},
		},
		{
			name: "2 段以上は .md ごとに 1 件。位置はそのファイルに届くリンク",
			files: map[string]string{
				s + "SKILL.md":            "[a](references/a.md)\n",
				s + "references/a.md":     "# a\n\n[b](b.md)\n",
				s + "references/b.md":     "[c](sub/c.md)\n",
				s + "references/sub/c.md": "# c\n",
			},
			want: []string{
				"references/a.md:3:1 参照が 2 段連鎖しています（SKILL.md → references/a.md → references/b.md）。SKILL.md から直接リンクしてください",
				"references/b.md:1:1 参照が 3 段連鎖しています（SKILL.md → references/a.md → references/b.md → references/sub/c.md）。SKILL.md から直接リンクしてください",
			},
		},
		{
			name: "相互リンクで止まらず、1 件だけ出る",
			files: map[string]string{
				s + "SKILL.md":        "[a](references/a.md)\n",
				s + "references/a.md": "[b](b.md)\n",
				s + "references/b.md": "[a](a.md) [b](b.md)\n",
			},
			want: []string{"references/a.md:1:1 参照が 2 段連鎖しています（SKILL.md → references/a.md → references/b.md）。SKILL.md から直接リンクしてください"},
		},
		{
			name: ".md でないファイルと他の SKILL の .md は数えない",
			files: map[string]string{
				s + "SKILL.md":                     "[a](references/a.md)\n",
				s + "references/a.md":              "[img](../assets/x.png) [o](../../b/references/x.md)\n",
				s + "assets/x.png":                 "png",
				".claude/skills/b/SKILL.md":        "[x](references/x.md)\n",
				".claude/skills/b/references/x.md": "# x\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idx, repo := repoIndex(t, false, tt.files)
			dir := repo + "/" + s
			var got []string
			for _, d := range diagnosticsOf(idx, "W002") {
				if d.Severity != index.SeverityWarn || d.SkillID != repo+"/.claude/skills/a" {
					t.Errorf("diagnostic = %+v, want warn for skill a", d)
				}
				got = append(got, fmt.Sprintf("%s:%d:%d %s", strings.TrimPrefix(d.Location.File, dir), d.Location.Line, d.Location.Column, d.Message))
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("W002 =\n%q\nwant\n%q", got, tt.want)
			}
		})
	}
}
