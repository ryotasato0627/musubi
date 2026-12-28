# musubi 要件定義

リポジトリ内の Claude Code SKILL を管理する CLI ツール **musubi** の要件をまとめる。実現方法は [design.md](./design.md) に書く。

- 機能要件は `F-xx`、非機能要件は `NFR-xx`、検証ルールは `E/W/Ixxx` の ID で参照する
- design.md はこれらの ID を引いて、どの要件をどう実現するかを書く

---

## 1. 背景と目的

Claude Code で Agent / Skill / Docs を組み合わせた開発フローを作ると、`.claude/skills/` 配下の SKILL がすぐに増える。数が増えると「どの SKILL がどれを前提にしているか」「仕様違反や壊れた参照がないか」「消してよい SKILL はどれか」を目視で追うのが難しくなる。

musubi の目的は次の 3 つ。

1. リポジトリ内 SKILL の **一覧・検証・作成・改名・削除** を CLI で一貫して行えるようにする
2. SKILL 間の **依存関係を宣言・検出** し、壊れた依存や循環を CI で止められるようにする
3. 依存関係を **グラフで俯瞰** できるようにする（GUI は CLI の解析結果を表示するだけ）

想定規模は 1 リポジトリあたり数十〜100 SKILL 程度（要確認）。

## 2. 用語

| 用語 | 意味 |
| --- | --- |
| SKILL | `SKILL.md` を持つディレクトリ。Agent Skills 仕様に従う |
| 探索ルート | SKILL を探すディレクトリ。`.claude/skills/` に固定 |
| 依存宣言 | SKILL の frontmatter に書く、他 SKILL との関係（`deps.requires` など） |
| 推論エッジ | 宣言ではなく本文から検出した関係（ファイル参照・言及） |
| 診断 | 検証ルールに違反した箇所の報告。error / warn / info の重大度を持つ |

## 3. 前提：Agent Skills 仕様の要点

SKILL は `SKILL.md` を持つディレクトリで、任意で `scripts/` `references/` `assets/` を置ける（agentskills.io の仕様）。musubi が検証の拠り所にする frontmatter の制約は次のとおり。

| フィールド | 必須 | 制約 |
| --- | --- | --- |
| `name` | ○ | 1〜64 文字。小文字英数字とハイフンのみ。先頭・末尾ハイフン不可、`--` 不可。**親ディレクトリ名と一致** |
| `description` | ○ | 1〜1024 文字。何をするか＋いつ使うか |
| `license` |  | ライセンス名または同梱ファイル名 |
| `compatibility` |  | 1〜500 文字。環境要件 |
| `metadata` |  | **文字列→文字列** のマップ。クライアント独自の情報置き場 |
| `allowed-tools` |  | スペース区切り。実験的 |

本文に関する推奨：`SKILL.md` は 500 行以内、参照ファイルは SKILL ルートからの相対パスで、参照の連鎖は 1 段まで。Claude Code はこれに独自の frontmatter キーを追加している。

claude-code プロファイル（既定）で許可する最上位の frontmatter キーは次の 20 個で、この表を W003 の許可リストとする（[ADR-0026](../adr/0026-claude-code-profile-keys.md)）。Agent Skills 仕様の 6 キーは上の表と同じ。Claude Code のキーは、Claude Code の Skills ドキュメント（https://code.claude.com/docs/en/skills の Frontmatter reference）で 2026-12-06 に確認した。Agent Skills 仕様の出典は agentskills.io。表に無いキーは W003 になる。`metadata` の中のキーは対象外。

| キー | 出典 |
| --- | --- |
| `name` | Agent Skills 仕様 |
| `description` | Agent Skills 仕様 |
| `license` | Agent Skills 仕様 |
| `compatibility` | Agent Skills 仕様 |
| `metadata` | Agent Skills 仕様 |
| `allowed-tools` | Agent Skills 仕様 |
| `when_to_use` | Claude Code |
| `argument-hint` | Claude Code |
| `arguments` | Claude Code |
| `disable-model-invocation` | Claude Code |
| `user-invocable` | Claude Code |
| `disallowed-tools` | Claude Code |
| `model` | Claude Code |
| `effort` | Claude Code |
| `context` | Claude Code |
| `agent` | Claude Code |
| `background` | Claude Code |
| `hooks` | Claude Code |
| `paths` | Claude Code |
| `shell` | Claude Code |

キーの大文字小文字は区別する（`when_to_use` だけがアンダースコア区切り）。Claude Code のドキュメントでキーが増減したら、この表と実装の一覧を同じ変更で更新する。

**重要な前提：仕様には依存関係を表すフィールドが無い。** Claude Code も SKILL 間の依存を解決しない。したがって依存関係は musubi が独自に定義する「人間と CI のための宣言」であり、仕様準拠を壊さない形（`metadata` の利用）で載せる。

## 4. スコープ

**やること（v1）**

- リポジトリ内 SKILL の探索（`.claude/skills/` のみ。Claude Code の SKILL だけを対象とし、他エージェント向けディレクトリは扱わない）
- 一覧・詳細表示・検証（lint）・雛形作成・改名・削除
- 依存宣言の読み取りと解析（欠落・循環・逆引き）、暗黙参照の推論
- グラフのエクスポート（Mermaid / DOT / JSON）
- ローカル GUI での依存グラフ閲覧（閲覧専用）
- CI 連携（終了コード、JSON / SARIF 出力）

**やらないこと（v1）**

- 外部リポジトリやレジストリからの SKILL 取り込み・バージョン解決（将来検討。当面はシンボリックリンクと git submodule で取り込む）
- GUI 上での編集（v1.0 までは閲覧専用。v1.0 の後に見直す）
- SKILL の実行や品質評価（evals）
- `scripts/` 配下のコード実行（解析は静的のみ）
- ユーザー共通の `~/.claude/skills` の管理

## 5. 機能要件

| ID | 機能 | 概要 | 優先度 |
| --- | --- | --- | --- |
| F-01 | 探索 | `.claude/skills/` 配下から `SKILL.md` を持つディレクトリを列挙する。`.gitignore` を尊重する | Must |
| F-02 | 一覧 | 名前・依存数・被依存数・行数・診断状態を表で表示する | Must |
| F-03 | 詳細表示 | 1 SKILL の frontmatter、ファイル構成、依存・被依存、診断を表示する | Must |
| F-04 | 検証（lint） | 仕様準拠・壊れた参照・依存の欠落と循環をチェックする（7 章のルール）。ルールごとに重大度を変更できる。他 SKILL へのファイル参照の検出もここに含む | Must |
| F-05 | 雛形作成 | 名前規則を満たす SKILL を雛形から生成する | Must |
| F-06 | 依存宣言の読み取り | `metadata` 上の依存宣言を解析する | Must |
| F-07 | 依存解析 | 依存ツリー、逆引き（誰に使われているか）、循環検出 | Must |
| F-08 | エクスポート | Mermaid / DOT / JSON でグラフを出力する | Should |
| F-09 | GUI ビューア | ブラウザで依存グラフを閲覧する（閲覧専用） | Should |
| F-10 | 改名 | ディレクトリ名・`name`・他 SKILL からの依存宣言とリンクを一括更新する | Should |
| F-11 | 削除 | 被依存がある場合は停止する（`--force` で続行） | Should |
| F-12 | 言及の推論 | 本文中の他 SKILL への言及を検出し、宣言漏れの可能性を知らせる | Should |
| F-13 | 自動修正 | `lint --fix` で機械的に直せる違反を修正する | Could |
| F-14 | サイズ見積もり | 行数・トークン概算を表示し、肥大化した SKILL を可視化する | Could |
| F-15 | 外部取り込み | 他リポジトリの SKILL を取り込み、ロックファイルで固定する | Could（将来） |
| F-16 | watch | ファイル変更を監視して再解析する（GUI と連動） | Could |
| F-17 | 他サービス対応 | Kiro・Antigravity・Codex など他の開発エージェントの SKILL に対応する | Could（将来） |
| F-18 | 初期化 | `.musubi/config.toml` を既定値で生成し、`.musubi/backup/` を `.gitignore` に追加する | Must |

## 6. 依存関係の要件

依存は「宣言されたもの」と「本文から推論したもの」を分けて扱う。宣言は CI で強制し、推論は気づきを与えるだけにする。

### 6.1 依存の種類

| 種別 | 由来 | 宣言・検出方法 | 意味 | 検証時の扱い |
| --- | --- | --- | --- | --- |
| `requires` | 宣言 | `metadata` の `deps.requires` | 内容・運用・保守上、相手の存在や内容を前提にしている | 欠落＝error、循環＝error |
| `related` | 宣言 | `metadata` の `deps.related` | 併用すると良い。対称な関係で、片側に書けば両方向から辿れる | 欠落＝warn、循環は許容 |
| `file-ref` | 推論 | 本文のリンクが他 SKILL のディレクトリを指している（例 `../api-review/references/x.md`） | 他 SKILL のファイルに直接依存している | warn。`requires` での宣言を促す |
| `mention` | 推論 | 本文に他 SKILL 名が出現する | 弱い関連 | info。宣言が無ければ「宣言漏れの可能性」として表示 |

### 6.2 `requires` の定義

この SKILL の内容・運用・保守において、別の SKILL の存在または内容を前提とする関係。**実行時の自動ロードや依存解決を保証するものではない。** Claude Code は宣言を読まないので、`requires` を書いても相手の SKILL が一緒に読み込まれるわけではない。musubi が保証するのは「前提にしている SKILL がリポジトリ内に存在し、循環していないこと」だけである。

### 6.3 宣言の書き方

`metadata` は文字列→文字列なので、キーは入れ子にせず `deps.requires` のようにフラットに書く。リストはカンマ区切りで、CLI 引数の `--requires a,b` と揃える。

```yaml
---
name: api-review
description: API変更のレビュー手順。PRにAPI変更が含まれるときに使う。
metadata:
  deps.requires: "repo-conventions,test-writing"
  deps.related: "adr-writer"
---
```

- キーは `deps.` 接頭辞にまとめ、ツール名から切り離す。ツールを改名しても利用者の SKILL.md を書き換えずに済む
- 宣言は SKILL 自身と一緒に移動するので、ディレクトリの移動やコピーで不整合が起きにくい
- 仕様の範囲内なので、他のエージェントや Claude Code はキーを無視するだけで壊れない
- 不採用案：リポジトリ直下の設定ファイルで依存を集中管理する案。一覧性は高いが、SKILL の改名・移動時に設定ファイル側の更新漏れが起きやすい

### 6.4 推論の抑制

推論は設定で種別ごとに無効にできる。個別に抑制する書き方は次のとおり。

| 書き方 | 範囲 |
| --- | --- |
| `<!-- musubi-ignore mention -->` | 直後の 1 ブロック（段落・リスト項目・表など） |
| `<!-- musubi-ignore-file mention -->` | そのファイル全体 |
| `metadata` の `deps.ignore: "mention"` | その SKILL 全体 |

「その行だけ」は、Markdown では段落の折り返し方で意味が変わるので採用しない。

## 7. 検証ルール

| ID | 内容 | 既定 |
| --- | --- | --- |
| E001 | frontmatter が無い、または YAML として不正 | error |
| E002 | `name` の規則違反（文字列でないものを含む）、またはディレクトリ名と不一致 | error |
| E003 | `requires` の参照先が存在しない | error |
| E004 | `requires` が循環している（自己依存を含む） | error |
| E005 | `name` の重複（探索ルートが 1 つなので通常は起きない。将来ルートが増えたときのために残す） | error |
| E006 | `description` が空、文字列でない、または 1024 文字超 | error |
| E007 | 本文のリンク先ファイルが存在しない（大文字小文字の違いも不一致とする） | error |
| E008 | 探索エラー（読み取り権限が無い、リンク切れのシンボリックリンクなど） | error |
| E009 | `metadata` が文字列→文字列のマップでない（マップでない、キーまたは値が文字列でない）、`deps.*` の値が空・空の要素や重複を含む、または未知の `deps.*` キー | error |
| W001 | `SKILL.md` が 500 行超 | warn |
| W002 | 参照が連鎖している（SKILL.md → a.md → b.md のように 2 段以上）。`references/sub/x.md` のようなディレクトリの深さは問わない | warn |
| W003 | 許可リスト外の frontmatter キー | warn |
| W004 | SKILL の境界を越えるファイル参照（他 SKILL・どの SKILL でもないリポジトリ内のパス・リポジトリ外・絶対パス） | warn |
| W005 | `related` の参照先が存在しない | warn |
| W006 | 標準配置外の SKILL.md（探索ルート直下、または 2 階層以上の深さ）。SKILL として扱わない | warn |
| W007 | SKILL へのシンボリックリンクがリポジトリ外を指している（設定で許可したリンク先は除く） | warn |
| I001 | 本文で言及しているが依存宣言が無い | info |
| I002 | どこからも参照されない `references/` のファイル | info |

- **W004 の位置づけ：** Agent Skills の仕様は参照を SKILL ルートからの相対パスで書くよう推奨しているだけで、`../` を明示的に禁止してはいない。W004 は仕様違反の検出ではなく、「SKILL は自己完結させ、他 SKILL に頼るなら `requires` で宣言する」という musubi の運用ルールである
- **W004 の範囲：** 自分の SKILL の外を指す参照はすべて対象にする。リポジトリ内でどの SKILL でもないパス（`../shared/x.md`、`../../../README.md`）も含み、リンク先が無ければ E007 も出す（v0.1 計画の D14。リポジトリ内なら出さない案は、SKILL を別の場所へ移すと切れる参照に気づけないため採らない）
- **W002 の段数：** SKILL.md からの最短の段数で数える。SKILL.md が直接リンクするファイルは、他のファイルからリンクされていても 1 段とみなし、出さない（v0.1 計画の D16。2 段目以降のリンクをすべて数える案は、参照ファイル同士の相互リンクがほぼすべて警告になるため採らない）
- **有効になる段階：** W004 はパス解決だけで判定でき、E007 と同じ仕組みで動くので v0.1 から有効にする。I001 は言及の推論（F-12）に依存するため、v0.2 で F-12 と同時に追加する
- **E007 の細部：**
  - 調べる範囲：SKILL.md の本文と、SKILL.md からリンクでたどれる同じ SKILL 内の `.md` のリンクを調べる。W004 も同じ範囲とする。たどれない `.md` の中のリンクは調べない（PR #22 の D1、v0.1 計画の D15。SKILL.md だけとする案は `references/` の中のリンク切れを見逃すため、SKILL 内のすべての `.md` を調べる案は、SKILL.md からたどれない下書きやメモの中のリンクまで error にしてしまうため採らない）
  - リンクの分類・正規化・存在とみなす条件は [design.md 3 章](design.md#3-リンク解析とパス解決f-04)に従う
- **E009 の細部：**
  - 件数：違反ごとに 1 件出す。空の要素と重複は要素ごとに 1 件（`deps.requires: ","` なら 2 件）。1 回の lint で全部直せるようにするため（PR #19 の D1。キーごとに最初の違反だけ 1 件出す案は、直すたびに次の違反が出て何度も実行が要るため採らない）
  - 重複の位置：2 回目以降の要素を主位置にし、最初の要素を関連位置に入れる。消すべき側を指せるようにするため（PR #19 の D2。最初の要素を主位置にして 1 件だけ出す案は、消すべき側を指せないため採らない）
  - 要素の位置：値が 1 行でエスケープを含まない文字列なら、要素ごとの列を指す（空の要素はカンマの直後）。それ以外（ブロック形式・エスケープを含む値）は値の位置を指す。E003 でもこの位置を使って要素を指せる（PR #19 の D3。常に値の位置を指す案は、どの要素が誤りか分かりにくいため採らない）
  - `metadata` の形：`metadata` がマップでない（`metadata: "x"`、`metadata: [a]`）場合と、文字列でないキー（`1: x`）は E009 とする。値の無い `metadata:` は空のマップとみなして出さない（空の frontmatter をキーの無いマップとする [ADR-0020](../adr/0020-frontmatter-structure-errors.md) とそろえる）。`metadata` の中の null は、`deps.*` なら値が空、それ以外のキーなら文字列でない値として扱う（PR #19 の D4。マップでない場合を E001 にする、または出さない案は、YAML としては正しく `metadata` の定義の違反なので採らない。キーは値ではないので対象外にする案は、仕様が文字列→文字列のマップと定めているため採らない）
  - 大文字小文字：区別する。`Deps.requires` は普通の `metadata` キーで対象外、`deps.Requires` は未知の `deps.*` キーとする。重複の比較も区別する（`a,A` は重複にしない。`name` は小文字だけなので `A` は E003 で検出される）。`[frontmatter].extra_keys` の照合（[ADR-0027](../adr/0027-extra-keys-in-v01.md)）とそろえる（PR #19 の D5。区別しない案は、同じ書き方を別のキーとして扱う規則が増え、他のキーの比較とずれるため採らない）
- **終了コードとの関係：** error が 1 件でもあれば失敗とする。warning だけでは失敗にしない（`--max-warnings` で上限を指定した場合を除く）。導入直後に既存 SKILL の warning で CI が落ちるのを避けるため

## 8. 非機能要件

| ID | 区分 | 要件 |
| --- | --- | --- |
| NFR-01 | 性能 | 100 SKILL 規模で `lint` / `graph` が 1 秒程度で終わること（目標値）。計測条件は 100 SKILL、1 SKILL あたり 10 ファイル・平均 200 行、リンク合計数百件 |
| NFR-02 | 移植性 | macOS / Linux / Windows で動作し、1 コマンドで導入できること |
| NFR-03 | オフライン | ネットワーク不要で全機能が動くこと |
| NFR-04 | 安全性 | 既定は読み取り専用。書き込み系（`new` `rename` `rm` `--fix`）は `--dry-run` と差分表示を持つ。`scripts/` は実行しない。GUI サーバーは localhost のみで待ち受け、書き込み API を持たない |
| NFR-05 | 出力の安定性 | JSON 出力に `schemaVersion` を持たせ、並び順を決定的にする（git の差分が読める） |
| NFR-06 | CI 親和性 | 終了コードで成否を返す。JSON / SARIF 出力、色なしモードを持つ |
| NFR-07 | 拡張性 | 検証ルールは ID 単位で有効・無効・重大度を変更できる。ルール追加が 1 ファイルで済む |

## 9. リリース計画

| 段階 | 含める機能 | 到達点 |
| --- | --- | --- |
| v0.1（MVP） | F-01〜F-07、F-18：`init` `list` `show` `new` `lint` `deps` | 手元と CI で検証できる |
| v0.2 | F-08 エクスポート、F-12 言及の推論（I001 を有効化）、F-10 改名、F-11 削除 | Mermaid を PR に貼れる。安全に改名・削除できる |
| v0.3 | F-09 GUI、F-16 watch | ブラウザで依存関係を俯瞰できる（閲覧のみ） |
| v1.0 | F-13 `--fix`、JSON スキーマ固定、ルール設定の安定化 | 外部から依存されても壊れない |
| 将来 | F-14 サイズ見積もり、F-15 外部取り込み、F-17 他サービス対応 | 複数リポジトリで SKILL を共有 |
