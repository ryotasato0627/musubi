package claude

// Profile は frontmatter のプロファイルの名前（design.md 7・10 章）。設定 [frontmatter].profile の値。
const Profile = "claude-code"

// standardKeys は Agent Skills 仕様の frontmatter キー（requirements.md 3 章の許可キーの表、ADR-0026）。
var standardKeys = []string{
	"name",
	"description",
	"license",
	"compatibility",
	"metadata",
	"allowed-tools",
}

// extensionKeys は Claude Code が Agent Skills 仕様に追加した frontmatter キー（requirements.md 3 章の許可キーの表、ADR-0026）。
var extensionKeys = []string{
	"when_to_use",
	"argument-hint",
	"arguments",
	"disable-model-invocation",
	"user-invocable",
	"disallowed-tools",
	"model",
	"effort",
	"context",
	"agent",
	"background",
	"hooks",
	"paths",
	"shell",
}

// FrontmatterKeys は claude-code プロファイルで許可する最上位の frontmatter キー（W003、requirements.md 3 章の表）を返す。
// 呼び出し側が変更しても影響しないよう、毎回新しいスライスを返す。
func FrontmatterKeys() []string {
	keys := make([]string, 0, len(standardKeys)+len(extensionKeys))
	keys = append(keys, standardKeys...)
	return append(keys, extensionKeys...)
}
