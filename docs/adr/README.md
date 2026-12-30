# ADR（Architecture Decision Record）

> 対象読者：設計判断の経緯を追いたい人、判断を覆す前に背景を確かめたい人
> 次に読むもの：決定済み事項の一覧 → [design.md 12 章](../spec/design.md#12-設計判断の記録)

musubi の設計判断を 1 件ずつ記録する。何を決めたかに加えて、なぜそうしたか、何と比べたかを残す。

- 書き方は `.claude/skills/adr-writer/SKILL.md`、形式は `.claude/skills/adr-writer/templates/adr.md`
- 決定済み事項の索引は [design.md 12 章](../spec/design.md#12-設計判断の記録)。詳細はこちらが正
- `承認` の ADR は書き換えない。判断を変えるときは新しい ADR で置き換える

| 番号 | タイトル | 状態 | 日付 |
| --- | --- | --- | --- |
| [0001](0001-record-decisions-as-adr.md) | 設計判断を ADR で記録する | 承認 | 2026-11-22 |
| [0002](0002-yaml-library.md) | frontmatter の YAML 解析に goccy/go-yaml を使う | 承認 | 2026-11-22 |
| [0003](0003-toml-library.md) | 設定ファイルの TOML 解析に BurntSushi/toml を使う | 承認 | 2026-11-22 |
| [0004](0004-go-version.md) | Go は最新の安定版を使う | 承認 | 2026-11-22 |
| [0005](0005-ci-github-actions.md) | CI は GitHub Actions で 3 OS を検証する | 承認 | 2026-11-22 |
| [0006](0006-depguard-layer-rules.md) | レイヤー間の依存方向を depguard で強制する | 承認 | 2026-11-22 |
| [0007](0007-init-lint-rules-commented.md) | musubi init は [lint.rules] の例をコメントにして生成する | 承認 | 2026-11-29 |
| [0008](0008-missing-config-flag-file.md) | --config で指定したファイルが無ければ終了コード 2 にする | 承認 | 2026-11-29 |
| [0009](0009-runtime-error-exit-code.md) | 実行時エラーの終了コードは 1 にする | 承認 | 2026-11-30 |
| [0010](0010-e2e-testscript.md) | E2E テストに testscript を使う | 承認 | 2026-12-05 |
| [0011](0011-no-ignore-lint-option.md) | --no-ignore は lint のオプションにする | 承認 | 2026-12-05 |
| [0012](0012-whole-file-location.md) | ファイル全体に対する診断の位置は行・列を 0 にする | 承認 | 2026-12-05 |
| [0013](0013-diagnostic-order.md) | 診断は重大度 → ルール ID → 位置 → SKILL → メッセージの順に並べる | 承認 | 2026-12-05 |
| [0014](0014-missing-skills-root.md) | 探索ルートが無いときは SKILL 0 件として扱う | 承認 | 2026-12-05 |
| [0015](0015-allowed-targets-paths.md) | `[symlinks].allowed_targets` の相対パスはリポジトリのルートから解決する | 承認 | 2026-12-05 |
| [0016](0016-repository-root.md) | 「リポジトリ」は .git を持つ最も近い祖先とする | 承認 | 2026-12-05 |
| [0017](0017-verbose-duplicates.md) | 二重検出で除いたものは --verbose のとき stderr に出し、後続の PR で入れる | 承認 | 2026-12-05 |
| [0018](0018-duplicate-all-links.md) | 同じ実体を指すものが全部リンクなら、相対パスの昇順で最初のものを残す | 承認 | 2026-12-05 |
| [0019](0019-non-string-name-description.md) | 文字列でない name は E002、文字列でない description は E006 にする | 承認 | 2026-12-05 |
| [0020](0020-frontmatter-structure-errors.md) | キーの重複とマップでない frontmatter は E001、空の frontmatter は E002・E006 にする | 承認 | 2026-12-05 |
| [0021](0021-frontmatter-diagnostic-location.md) | frontmatter の診断の位置は、無ければファイル全体、閉じていない・キーが無ければ 1 行 1 列、値が null ならキーの位置にする | 承認 | 2026-12-05 |
| [0022](0022-e005-per-group.md) | E005 は同じ name のまとまりごとに 1 件出し、主位置は ID 最小の SKILL にする | 承認 | 2026-12-05 |
| [0023](0023-blank-description.md) | 空白だけの description は空とみなして E006 にする | 承認 | 2026-12-05 |
| [0024](0024-e001-yaml-error-message.md) | E001 のメッセージには YAML ライブラリの説明を英語のまま含める | 承認 | 2026-12-05 |
| [0025](0025-e002-first-violation.md) | E002 は SKILL ごとに最初に見つかった違反を 1 件だけ出す | 承認 | 2026-12-05 |
| [0026](0026-claude-code-profile-keys.md) | claude-code プロファイルの許可キーの一覧を requirements.md に表で載せ、正とする | 承認 | 2026-12-06 |
| [0027](0027-extra-keys-in-v01.md) | `[frontmatter].extra_keys` は v0.1 で W003 に反映する | 承認 | 2026-12-06 |
| [0028](0028-profile-fixed-claude-code-in-v01.md) | v0.1 では `[frontmatter].profile` の値によらず claude-code の許可キーで検証する | 承認 | 2026-12-06 |
| [0029](0029-record-destination-by-content.md) | 判断の記録先は中身で振り分け、ADR は版をまたぐ設計判断に限る | 承認 | 2026-12-09 |
| [0030](0030-settle-reversible-details.md) | 仕様に無い細部のうち後から変えやすいものは推奨案で確定し、PR で報告する | 承認 | 2026-12-30 |
