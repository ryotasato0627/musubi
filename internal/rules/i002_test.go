package rules

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// I002: references/ 以下のファイルのうち、調べたどのリンクからも参照されていないものに、ファイル全体の位置で出る。
// ディレクトリへのリンクがあれば、その中のファイルには出ない（D22）。
func TestI002_Unreferenced(t *testing.T) {
	const s = ".claude/skills/a/"
	tests := []struct {
		name  string
		files map[string]string
		want  []string // 出るファイル（SKILL のディレクトリからの相対）
	}{
		{
			name: "SKILL.md・たどった .md・他の SKILL からのリンクで参照されていれば出ない",
			files: map[string]string{
				s + "SKILL.md":              "[a](references/a.md) [img](references/img.png)\n",
				s + "references/a.md":       "[b](sub/b.md)\n",
				s + "references/img.png":    "png",
				s + "references/sub/b.md":   "# b\n",
				s + "references/c.md":       "# c\n",
				".claude/skills/b/SKILL.md": "[c](../a/references/c.md)\n",
			},
		},
		{
			name: "どこからもリンクされていなければ、深さを問わず出る",
			files: map[string]string{
				s + "SKILL.md":            "# a\n",
				s + "references/x.md":     "# x\n",
				s + "references/sub/y.md": "# y\n",
			},
			want: []string{"references/sub/y.md", "references/x.md"},
		},
		{
			name: "SKILL.md からたどれない .md からのリンクと、大文字小文字の違うリンクは参照とみなさない",
			files: map[string]string{
				s + "SKILL.md":        "[x](references/X.md)\n",
				s + "draft.md":        "[x](references/x.md)\n",
				s + "references/x.md": "# x\n",
			},
			want: []string{"references/x.md"},
		},
		{
			name: "ディレクトリへのリンクがあれば、その中のファイルには出ない",
			files: map[string]string{
				s + "SKILL.md":               "[docs](references/sub/)\n",
				s + "references/sub/x.md":    "# x\n",
				s + "references/sub/in/y.md": "# y\n",
				s + "references/subx/w.md":   "# w\n",
				s + "references/z.md":        "# z\n",
			},
			want: []string{"references/subx/w.md", "references/z.md"},
		},
		{
			name: "references/ そのものへのリンクがあれば出ない",
			files: map[string]string{
				s + "SKILL.md":        "[資料](references/)\n",
				s + "references/x.md": "# x\n",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idx, repo := repoIndex(t, false, tt.files)
			dir := repo + "/" + s
			var got []string
			for _, d := range diagnosticsOf(idx, "I002") {
				rel := strings.TrimPrefix(d.Location.File, dir)
				want := index.Diagnostic{RuleID: "I002", Severity: index.SeverityInfo, SkillID: repo + "/.claude/skills/a",
					Message:  rel + " はどこからも参照されていません（リンクするか、不要なら削除してください）",
					Location: &index.Location{File: d.Location.File}}
				if !reflect.DeepEqual(d, want) {
					t.Errorf("diagnostic =\n%+v\nwant\n%+v", d, want)
				}
				got = append(got, rel)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("I002 = %q, want %q", got, tt.want)
			}
		})
	}
}
