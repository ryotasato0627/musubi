package claude

// SkillsRoot は探索ルート（リポジトリルートからの相対パス）。固定で、設定では変えられない（design.md 2・12 章）。
// --root はテスト用にこの値を 1 つだけ上書きする。
const SkillsRoot = ".claude/skills"

// SkillFile は SKILL の本体ファイル名。この名前のファイルを持つディレクトリを SKILL とみなす（F-01）。
const SkillFile = "SKILL.md"
