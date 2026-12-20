package rules

import (
	"fmt"

	"github.com/ryotasato0627/musubi/internal/adapters/claude"
	"github.com/ryotasato0627/musubi/internal/core/index"
)

// W003: 許可リスト外の frontmatter キー（requirements.md 7 章）。許可リストは claude-code プロファイルのキー
// （design.md 7 章の既定、ADR-0026）に [frontmatter].extra_keys を足したもの（ADR-0027）。
// 対象は最上位のキーだけで、metadata の中のキーは見ない。キーごとに 1 件、位置はキー。
func init() {
	register(Rule{ID: "W003", Severity: index.SeverityWarn, Check: checkW003})
}

// allowedKeys は W003 で許可するキー。プロファイルのキーと extra のキーを合わせる。大文字小文字は区別する。
func allowedKeys(extra []string) map[string]bool {
	m := map[string]bool{}
	for _, k := range claude.FrontmatterKeys() {
		m[k] = true
	}
	for _, k := range extra {
		m[k] = true
	}
	return m
}

func checkW003(idx *index.Index, opts Options) []Finding {
	allowed := allowedKeys(opts.ExtraKeys)
	var fs []Finding
	for _, fm := range idx.Frontmatters {
		if fm.Err != nil {
			continue // E001 で報告する
		}
		for _, k := range fm.Fields.Keys {
			if allowed[k.Name] {
				continue
			}
			fs = append(fs, Finding{
				SkillID:  fm.SkillID,
				Message:  fmt.Sprintf("frontmatter のキー %q は %s プロファイルで許可されていません（独自の情報は metadata の下に書いてください）", k.Name, claude.Profile),
				Location: at(fm.File, k.Pos),
			})
		}
	}
	return fs
}
