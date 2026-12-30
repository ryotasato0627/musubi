package index

// SchemaVersion は IndexSnapshot の形式の版（design.md 8 章、NFR-05）。互換性を壊す変更で上げる。
const SchemaVersion = 1

// Skill は 1 つの SKILL（design.md 8 章）。ID が内部の識別子で、Name は表示と依存宣言に使う。
// 行数・ファイル一覧などは、それを解析する段階で追加する。
type Skill struct {
	ID   string `json:"id"`   // 探索ルートを含む相対パス（/ 区切り）。例 ".claude/skills/api-review"
	Name string `json:"name"` // frontmatter の name。文字列で得られなければディレクトリ名
	Dir  string `json:"dir"`  // SKILL のディレクトリ（/ 区切り）
	Root string `json:"root"` // 探索ルート（/ 区切り）
}

// Location はファイル上の位置。Line と Column は 1 始まりで、0 はファイル全体を指す。
type Location struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// Severity は診断の重大度。
type Severity string

// 重大度の値（requirements.md 7 章の「既定」列）。
const (
	SeverityError Severity = "error"
	SeverityWarn  Severity = "warn"
	SeverityInfo  Severity = "info"
)

// Diagnostic は検証ルールの診断 1 件。作るのは internal/rules だけ（design.md 1 章）。
type Diagnostic struct {
	RuleID   string     `json:"ruleId"`            // "E003" など
	Severity Severity   `json:"severity"`          // "error" | "warn" | "info"
	SkillID  string     `json:"skillId,omitempty"` // SKILL に属さないもの（W006 など）は空
	Message  string     `json:"message"`
	Location *Location  `json:"location,omitempty"`
	Related  []Location `json:"related,omitempty"`
	Fixable  bool       `json:"fixable"`
}

// EdgeKind はエッジの種類（requirements.md 6.1）。
type EdgeKind string

// エッジの種類。
const (
	EdgeRequires EdgeKind = "requires"
	EdgeRelated  EdgeKind = "related"
	EdgeFileRef  EdgeKind = "file-ref"
	EdgeMention  EdgeKind = "mention"
)

// エッジの由来（Edge.Origin）。
const (
	OriginDeclared = "declared"
	OriginInferred = "inferred"
)

// Resolution はエッジの名前解決の結果（design.md 4.1）。
type Resolution string

// 名前解決の結果。
const (
	ResolutionResolved  Resolution = "resolved"
	ResolutionMissing   Resolution = "missing"
	ResolutionAmbiguous Resolution = "ambiguous"
)

// Edge は SKILL 間の依存 1 本（design.md 8 章）。宣言は名前で書かれるので、解決前の名前も残す。
type Edge struct {
	FromID     string     `json:"fromId"`
	ToName     string     `json:"toName"` // 宣言に書かれた名前。推論エッジは相手の SKILL の name
	ToIDs      []string   `json:"toIds"`  // 解決後。missing なら空、ambiguous なら複数
	Kind       EdgeKind   `json:"kind"`
	Origin     string     `json:"origin"` // "declared" | "inferred"
	Resolution Resolution `json:"resolution"`
	Confidence string     `json:"confidence,omitempty"` // mention のみ: high | medium
	Location   *Location  `json:"location,omitempty"`
}

// IndexSnapshot は確定した解析結果。生成後は読み取り専用として扱い、CLI・エクスポート・GUI が共有する。
type IndexSnapshot struct {
	SchemaVersion int          `json:"schemaVersion"`
	Skills        []Skill      `json:"skills"`
	Edges         []Edge       `json:"edges"`
	Diagnostics   []Diagnostic `json:"diagnostics"`
}
