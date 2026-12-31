# musubi 設計書

[requirements.md](./requirements.md) の要件をどう実現するかをまとめる。要件は `F-xx` / `NFR-xx` / 検証ルール ID で参照する。

---

## 1. 全体構成

```mermaid
flowchart LR
  S[Scanner] --> P[Parser] --> R[Path Resolver] --> I[Index Builder] --> A[Analyzers] --> RU[Rules] --> SN[(IndexSnapshot<br/>確定・読み取り専用)]
  SN --> CLI[CLI 出力<br/>表・JSON・SARIF・終了コード]
  SN --> EX[エクスポート<br/>Mermaid・DOT・JSON]
  SN --> GUI[GUI<br/>musubi ui]
```

解析はすべてコアで 1 回だけ行い、その結果（`IndexSnapshot`）を CLI・エクスポート・GUI が共有する。`IndexSnapshot` は「確定した解析結果」として扱い、生成後は読み取り専用にする。CLI・エクスポート・GUI は依存関係を再計算しないので、CLI と GUI で結果が食い違うことがない。

診断（`Diagnostic`）を作るのは Rules だけにする。Scanner や Parser で起きたエラー（読み取り失敗、YAML 不正など）はその場で診断にせず事実として記録し、Rules が E001・E008 などに変換する。診断の出どころが 1 か所になり、重大度の上書きや無効化もそこで一括して効かせられる（NFR-07）。

Analyzers の解析は、Rules の入口で 1 回だけ行う。索引・解析結果・設定をまとめた 1 つの値を各ルールに渡し、個々のルールは解析を呼ばない。同じ解析結果から `IndexSnapshot.Edges` も作る（v0.1 計画の D20。ルールごとに必要な解析を呼ぶ案は、ルールが増えるほど同じ解析が何度も走るため採らない）。

| レイヤー | 責務 |
| --- | --- |
| Scanner | 探索ルート配下を走査し、`SKILL.md` を持つディレクトリを列挙する（2 章） |
| Parser | frontmatter（YAML）と本文（Markdown AST）を解析し、リンクと他 SKILL への言及を抽出するだけ。パスの解決や存在確認はしない |
| Path Resolver | 抽出したリンクを分類・正規化し、存在確認と「どの SKILL の中を指すか」の判定を行う（3 章） |
| Index / Graph | SKILL・ファイル・エッジの索引（Index Builder が構築）と、汎用のグラフ処理（隣接リスト、`FindCycles`・`Reachable`・`ReverseEdges`）。エッジの意味は解釈しない |
| Analyzers | Graph を使った意味的な解析。DependencyAnalyzer（`requires` の欠落・循環）、ReferenceAnalyzer（パス解決の結果）、InferenceAnalyzer（言及の推論）。診断は作らない |
| Rules | Analyzer の結果を診断に変換する。1 ルール 1 ファイルで、重大度の上書き・無効化もここで適用する |
| Presenters | CLI 表示、Mermaid / DOT / JSON / SARIF 出力、GUI 向け JSON API |

**設計原則**

- コマンドは薄く、ロジックはコアとルールに集める（テストしやすく、GUI からも再利用できる）
- 解析は純粋関数に寄せる：ファイルシステムの読み取り → スナップショット → 診断、の一方向
- 書き込み系コマンドは「変更計画を作る → 表示 → 適用」の 2 段構えにし、`--dry-run` を自然に実現する（6 章）
- キャッシュは入れず、毎回全体を解析する。差分解析が要るかは watch（F-16）を入れてから判断する（NFR-01）

## 2. 探索（F-01）

Scanner は後続すべての処理の入口なので、判断が要る点を先に決めておく。

| 項目 | 方針 |
| --- | --- |
| 探索ルート | `.claude/skills/` の 1 つに固定。`--root` でテスト用に 1 つだけ上書きできる |
| 探索ルートが無いとき | SKILL 0 件として扱い、エラーにしない（[ADR-0014](../adr/0014-missing-skills-root.md)） |
| 検出単位 | 探索ルート直下のディレクトリで `SKILL.md` を持つもの（`<root>/<name>/SKILL.md`）。Claude Code の標準配置に合わせる |
| 検出後の走査 | SKILL を見つけたディレクトリの中は付属ファイルとして扱い、その中でさらに SKILL を探さない |
| ルート直下の `SKILL.md` | SKILL として扱わず W006 |
| ネストした SKILL（`internal/security/SKILL.md` など） | SKILL として扱わず W006。`name` は親ディレクトリ名と一致させる必要があるため、分類用フォルダを許すと名前が衝突しやすい |
| シンボリックリンク | ルート直下のディレクトリへのリンクに限り、実体を解決して SKILL として扱う（共有 SKILL をリンクで置く運用に対応するため）。リンク先がリポジトリ外なら W007（設定 `[symlinks].allowed_targets` に書いたものは除く）。SKILL 内部のディレクトリへのリンクはたどらない（無限ループとルート外への脱出を防ぐ） |
| 二重検出 | 実体パスで重複を除き、リンク側を除外する。全部がリンクなら探索ルートからの相対パスの昇順で最初のものを残す（[ADR-0018](../adr/0018-duplicate-all-links.md)）。除いたものは `--verbose` のとき stderr に 1 行ずつ出す（[ADR-0017](../adr/0017-verbose-duplicates.md)） |
| リポジトリの範囲 | 探索ルートから上へたどり、`.git`（ディレクトリまたはファイル）を持つ最初のディレクトリ。無ければ探索ルート。W007・W004 の「リポジトリ外」はこれで判定する（[ADR-0016](../adr/0016-repository-root.md)） |
| `.gitignore` | ネストした `.gitignore` と `.git/info/exclude` を含めて従い、除外対象には入らない。go-git の gitignore パッケージで判定し、git コマンドには依存しない。`--no-ignore` で無効化 |
| `references/` の列挙（I002） | 各 SKILL の `references/` 以下を深さを問わず列挙し、通常のファイルだけを記録する。`.gitignore` に従い、シンボリックリンクは記録もたどりもしない（PR-6 の C3。シンボリックリンクも記録する案は、リンク先の実体を参照の有無で判断できず、SKILL の中のリンクをたどらない方針とも合わないため採らない） |
| 読み取りエラー | 握りつぶさず E008 として診断に出す。探索は続行し、終了コードは 1 |

## 3. リンク解析とパス解決（F-04）

Parser はリンクを抽出するだけにし、パスの解決や SKILL 間の関係の判定は後段に分ける。それぞれ単体でテストできるよう、処理は次の順で一方向に流す。

```
Markdown Parser → Link Extraction → Path Resolver → File Validation → Dependency Inference
```

**抽出の対象**

- 対象：インラインリンク、参照形式リンク（`[text][ref]`）、画像。goldmark の AST では参照形式も解決済みのリンクノードとして得られる
- 対象外：コードブロックとインラインコードの中、HTML コメントの中、生 HTML の `href`（v1 では扱わない）
- 言及（`mention`）の検出はリンク抽出とは別の処理で、インラインコード内の SKILL 名も対象にする（4.4）

**リンクの分類と扱い**

| 分類 | 例 | 扱い |
| --- | --- | --- |
| 外部 URL | `https://example.com` | 検証しない（ネットワークに出ない。NFR-03） |
| ページ内アンカー | `#usage` | 検証しない |
| SKILL 内の相対パス | `references/checklist.md` | 存在確認（E007）、参照の連鎖の確認（W002） |
| 他 SKILL のファイル | `../api-review/references/x.md` | 存在確認と W004。`file-ref` エッジを作る |
| どの SKILL でもないリポジトリ内のパス | `../shared/x.md`、`../../../README.md` | 存在確認（E007）と W004 |
| リポジトリ外・絶対パス | `/etc/hosts`、`../../../../x` | 存在確認はせず W004 |

例は `.claude/skills/<name>/SKILL.md` から書いた場合。探索ルートの外に出る相対パスも、リポジトリの範囲（2 章）の中なら存在を確かめる。リポジトリの外を指す相対パスと絶対パスは確かめない（PR #22 の D2。探索ルートの外は一律に確かめない案は、リポジトリの README や `docs/` への切れたリンクを見逃すため採らない）。

**Path Resolver が行う正規化**

1. `#` 以降と `?` 以降を取り除く（アンカー先の見出しの存在確認は v1 ではしない）
2. URL エンコードを戻す（`%20` → 空白）
3. リンクを書いたファイルのあるディレクトリを基準に結合し、`..` を正規化する
4. 正規化したパスが、自分の SKILL／他の SKILL／どの SKILL でもない、のどれに入るかを判定する
5. 大文字小文字だけが違うパスは macOS・Windows では見つかってしまうため、実ファイル名と完全一致しなければ E007 とする（Linux の CI と結果を揃える）

**正規化の細部**

- 外部 URL の判定：`//` で始まるか、`:` の前が 2 文字以上のスキーム（英字で始まり、英数字・`+`・`-`・`.` が続く）なら外部 URL とする。手順 1・2 より前に、書かれたままのリンクで判定する。1 文字は Windows のドライブ名とみなし、`C:/x` は絶対パスとする（PR #22 の D3。1 文字もスキームとみなす案は、Windows の絶対パスを外部 URL として扱い W004 の対象から外してしまうため採らない）
- 絶対パスの判定：手順 2 のあとで、`/` か `\` で始まるもの（`\\server\x` を含む）と、英字 1 文字と `:` で始まるもの（`C:/x`、`C:x`）を絶対パスとする。`%2F` で始まるリンクはデコード後に `/` で始まるので絶対パスになる（PR #22 の D3。デコード前に判定する案は、`%2Fetc/hosts` を相対パスとして探索ルートの中で探してしまうため採らない）
- `\` の扱い：先頭の `\` だけを絶対パスの印とし、それ以外の `\` は区切りとみなさず名前の一部とする。OS によって結果を変えないため（PR #22 の D3。`\` を区切りとみなす案は、Linux や Web 上では開けない Windows 流のリンクを通してしまうため採らない）
- デコードできないリンク：`%zz` のように戻せない書き方を含むリンクは、全体を書かれたままのファイル名として扱う（PR #22 の D3。存在しないとみなす案は、その名前の実ファイルを指すリンクまで E007 にしてしまうため採らない）
- 読み取りの失敗：存在を確かめる途中でディレクトリを読めなかった（権限が無いなど）リンクは E007 にせず、読めなかったパスごとに E008 を 1 件出す（同じパスを指すリンクが複数あっても 1 件）。存在しないことと、パスの途中がファイルであることは「存在しない」とする（PR #22 の D3。E007 にする案は、リンク先が無いのか読めないのかを区別できないため採らない）
- ディレクトリを指すリンク：`[dir](references/)` のようにディレクトリを指すリンクは、そのディレクトリがあれば存在するとみなす（PR #22 の D4。ファイルだけを存在とみなす案は、フォルダーを案内するリンクまで E007 にしてしまうため採らない）
- 末尾の `/`：`[x](SKILL.md/)` のようにファイル名の後ろに `/` が付いたリンクは、`/` を除いたファイルがあれば存在するとみなす（PR #22 の D5。E007 にする案は、リンク先のファイル自体は存在するため採らない）
- たどる `.md`（E007・W004 の調べる範囲。requirements.md 7 章）：SKILL.md から幅優先でリンクをたどり、同じ SKILL の中にあって存在する、拡張子が `.md`（小文字）の通常のファイルを読む。循環していても 1 ファイル 1 回だけ読む。SKILL の中のシンボリックリンク（ファイルへのもの・途中のディレクトリへのもの）を経由するファイルは読まない（2 章でディレクトリへのリンクをたどらないのと同じく、SKILL の外のファイルを読まないため）。たどったファイルを読めなければ、そのファイルの E008 を出して続ける（PR-6 の C1。拡張子の大文字小文字を問わない案は、`.MD` の名前がほぼ使われず、SKILL ごとの書き方の揺れまで読み込む理由が無いため採らない）

## 4. 依存解析（F-06・F-07・F-12）

### 4.1 SKILL の識別子と名前の解決

内部では実体パスから作る `ID` で SKILL を識別し、`name` は表示と依存宣言にだけ使う。依存宣言は名前で書かれているので、Index を作るときに ID へ解決する。

- 名前に当てはまる SKILL が 1 つ → `resolved`
- 該当なし → `missing`（E003 / W005）
- 同じ名前の SKILL が複数 → `ambiguous`。E005 を出し、そのエッジは循環検出と到達性計算から外す（どちらを指すか決められないため）。GUI では候補すべてへ点線で結ぶ

探索ルートが 1 つなので、名前の重複は通常は起きない。それでも ID を持つのは、制約違反があってもグラフを壊さずに表示するためと、将来ルートが増えたとき（F-15・F-17）に備えるため。

### 4.2 `related` の扱い

`related` は対称な関係として扱う。内部では有向エッジで持つが、逆引きでは両方向に辿れるようにする。両側に同じ宣言が書かれていれば 1 本に統合する。

### 4.3 循環検出（E004）

- 対象は `requires` のみ。`related` は循環を許容し、推論エッジ（`file-ref`・`mention`）と `ambiguous` なエッジは判定に含めない
- 自己依存（A が A を requires）も循環として扱う
- 強連結成分ごとに 1 件の診断にする。A → B → C → A なら E004 は 1 件で、含まれる SKILL とエッジをすべて持つ
- 診断の主な位置はグループ内で ID が最も小さい SKILL の宣言行にし、他のメンバーの宣言行は関連位置（`Diagnostic.Related`）として持たせる（出力を決定的にするため。NFR-05）

### 4.4 言及の推論（F-12）

本文に名前が出ただけでは依存とは限らない（「このリポジトリでは api-review を使わない」など）。そこで検出方法ごとに信頼度を付け、v0.2 では高・中だけを対象にする。言及から作るエッジ（`mention`）は信頼度（`Edge.Confidence`）を持ち、I001 のメッセージと GUI の表示に反映する。

| 段階 | 検出方法 | 信頼度 | v0.2 |
| --- | --- | --- | --- |
| 1 | `/api-review`（スラッシュコマンド形式） | 高 | 対象 |
| 2 | バッククォート内の `api-review` | 高 | 対象 |
| 3 | 「api-review スキル」「api-review SKILL」 | 中 | 対象 |
| 4 | 通常の文章中の名前 | 低 | 対象外 |

抑制コメント（requirements.md 6.4）は Parser が AST 上で解釈し、直後のブロック・ファイル・SKILL 単位で推論を止める。

## 5. CLI

### 5.1 コマンド

| コマンド | 用途 | 主なオプション | 要件 |
| --- | --- | --- | --- |
| `musubi init` | `.musubi/config.toml` を生成 |  | F-18 |
| `musubi list` | SKILL 一覧 | `--format`, `--filter error\|orphan\|cycle` | F-02 |
| `musubi show <name>` | 1 SKILL の詳細 | `--format` | F-03 |
| `musubi new <name>` | 雛形から SKILL を作成 | `--template`, `--requires a,b` | F-05 |
| `musubi lint [names…]` | 検証 | `--fix`, `--format table\|json\|sarif`, `--max-warnings`, `--no-ignore` | F-04, F-13 |
| `musubi deps <name>` | 依存ツリー／逆引き | `--reverse`, `--depth`, `--kind requires,related` | F-07 |
| `musubi graph` | グラフ出力 | `--format mermaid\|dot\|json`, `-o <file>`, `--focus <name>` | F-08 |
| `musubi ui` | GUI ビューア起動 | `--port`, `--watch`, `--no-open` | F-09, F-16 |
| `musubi rename <old> <new>` | 改名と参照の追従 | `--dry-run`, `--allow-dirty` | F-10 |
| `musubi rm <name>` | 削除（被依存チェック付き） | `--force`, `--dry-run`, `--allow-dirty` | F-11 |

共通オプション：`--config <path>`、`--root <dir>`（1 つだけ。既定の `.claude/skills` をテスト用に上書きする）、`--no-color`、`--quiet`、`--verbose`。

終了コード：`0` 成功 ／ `1` lint で error あり（または warning が `--max-warnings` 超過）、または実行時エラー（I/O の失敗など）／ `2` 使い方の誤り・設定エラー。`--max-warnings` の既定は無制限（終了コードの振り分けは [ADR-0009](../adr/0009-runtime-error-exit-code.md)）。

### 5.2 出力イメージ

```
$ musubi list
NAME              REQUIRES  USED BY  LINES  STATUS
api-review        2         0        142    error
repo-conventions  0         3        88     ok
test-writing      1         1        610    warn
```

```
$ musubi deps api-review
api-review
├── repo-conventions
└── test-writing
    └── repo-conventions (*)
(*) 既出
```

```
$ musubi lint
error  E003  api-review    requires "test-writer" が見つかりません（候補: test-writing）
warn   W001  test-writing  SKILL.md が 500 行を超えています（610 行）
warn   W004  adr-writer    ../api-review/references/x.md を直接参照しています（他の SKILL api-review のファイルです。頼るなら deps.requires で宣言してください）
1 error, 2 warnings
```

診断は重大度 → ルール ID → 位置 → SKILL → メッセージの順に並ぶ（[ADR-0013](../adr/0013-diagnostic-order.md)）。表・JSON・SARIF で同じ順にする。

W004 のメッセージは、リンク先の分類（3 章）ごとの補足を括弧書きで付ける。他 SKILL のファイルなら「他の SKILL `<name>` のファイルです。頼るなら deps.requires で宣言してください」、リポジトリ外なら「リポジトリの外のファイルです」、絶対パスなら「絶対パスです」、どの SKILL でもないリポジトリ内のパスなら「どの SKILL にも属さないファイルです」とする（PR #24 の D3。補足を付けない案は、どう直せばよいかが分からないため採らない）。

### 5.3 SARIF 出力（`--format sarif`）

GitHub Code Scanning に取り込めるよう、SARIF 2.1.0 で出力する（NFR-06）。

| SARIF | musubi |
| --- | --- |
| `tool.driver.rules[].id` / `shortDescription` | ルール ID（E003 など）とその説明 |
| `results[].ruleId` | 診断のルール ID |
| `results[].level` | error → `error`、warn → `warning`、info → `note` |
| `physicalLocation.artifactLocation.uri` | リポジトリルートからの相対パス |
| `physicalLocation.region` | `startLine` / `startColumn`（1 始まり） |
| `relatedLocations` | 循環グループの他メンバーなど |

ファイル位置を持たない診断（探索ルートそのものの読み取りエラーなど）は、探索ルートのパスに紐づける。CI では `github/codeql-action/upload-sarif` でアップロードする。

## 6. 書き込み系コマンドの安全性（F-10・F-11・F-13、NFR-04）

書き込み系コマンドは「変更計画を作る → 表示 → 適用」の流れで動く。変更計画は次の形にする。

```go
type ChangePlan struct {
	Operations []FileOperation
	Conflicts  []Conflict // 適用前に止めるべきもの（移動先が既に存在する など）
	Warnings   []Warning
}

type FileOperation struct {
	Kind       OpKind // write | rename | delete
	Path       string
	NewPath    string // rename のとき
	BeforeHash string // 計画作成時の内容のハッシュ
	After      []byte
}
```

**rename が変更するもの**

1. ディレクトリ名
2. `SKILL.md` の `name`
3. 他 SKILL の `deps.requires`
4. 他 SKILL の `deps.related`
5. 他 SKILL から `../<旧名>/…` で張られたリンク（直さないと E007 になるため）

本文中の言及（`mention`）は書き換えない。文脈によって意味が違うため、適用後に I001 として表示するだけにする。

**適用の手順**

1. 事前確認：対象ファイルのハッシュが計画作成時から変わっていない、移動先が存在しない、書き込み権限がある。1 つでも満たさなければ何も変更せずに終了する
2. git の作業ツリーに未コミットの変更があれば停止する（`--allow-dirty` で続行）。最終的な復旧手段は git に任せる
3. 変更前のファイルを `.musubi/backup/<日時>/` に退避する
4. 新しい内容を同じディレクトリの一時ファイルに書き、置き換える（ファイル単位では書きかけの状態が残らない）
5. ディレクトリの改名は最後に行う
6. 途中で失敗したら退避したファイルから元に戻す。戻せなかったファイルは一覧で表示する
7. 成功したら退避したファイルを削除する

複数ファイルにまたがる完全な原子性はファイルシステムでは保証できない。上の手順は、途中で失敗しても元に戻せる状態を保つためのものである。

**rm の仕様**

- 通常の `rm`：被依存があれば拒否する
- `rm --force`：被依存があっても削除する
- どちらの場合も、他 SKILL の依存宣言は自動で消さない（ユーザーが意図した関係まで失わないため）
- 削除後に残る診断（E003 など）を表示する

## 7. 設定ファイル

`.musubi/config.toml` に置く。無ければ既定値で動き、`--config` で別の場所も指定できる。`--config` で指定したファイルが無い場合は終了コード 2 にする（`musubi --config <path> init` はそのパスに生成する。[ADR-0008](../adr/0008-missing-config-flag-file.md)）。

```toml
[musubi]
schema = 1
# 探索ルートは .claude/skills に固定（設定できない）

[frontmatter]
profile = "claude-code"           # "agentskills" | "claude-code"：許可キーの集合
extra_keys = []                   # 独自に許可したいキー

[inference]
mentions = true                   # 本文中の言及を推論するか
file_refs = true                  # 他SKILLへのファイル参照を推論するか

[symlinks]
allowed_targets = []              # リポジトリ外を指してよいリンク先（W007 を出さない）。相対パスはリポジトリのルートから。そのパスと配下を許可し、glob と ~ は展開しない（ADR-0015）

[ui]
editor = "vscode"                 # 「エディタで開く」のリンク先: vscode | cursor など

[lint.rules]
W001 = "error"                    # 重大度の上書き
I001 = "off"

[new]
template = ".musubi/templates/default"
```

`musubi init` はこの内容を既定値として生成する。ただし `[lint.rules]` の 2 行は上書きの例なので、コメントにして生成する（[ADR-0007](../adr/0007-init-lint-rules-commented.md)）。

## 8. データモデル

JSON 出力と GUI がそのまま使う契約。`schemas/index.schema.json` で固定する（NFR-05）。

```go
// Skill は 1 つの SKILL。ID が内部の識別子で、Name は表示と依存宣言に使う
type Skill struct {
	ID            string      `json:"id"`   // 実体の相対パス。例 ".claude/skills/api-review"
	Name          string      `json:"name"` // frontmatter の name
	Dir           string      `json:"dir"`
	Root          string      `json:"root"`
	Frontmatter   Frontmatter `json:"frontmatter"`
	BodyLines     int         `json:"bodyLines"`
	TokenEstimate *int        `json:"tokenEstimate,omitempty"`
	Files         []string    `json:"files"`
}

// Frontmatter は仕様で型が決まっているフィールドと、それ以外を分けて持つ
type Frontmatter struct {
	Name          string            `json:"name"`
	Description   string            `json:"description"`
	License       string            `json:"license,omitempty"`
	Compatibility string            `json:"compatibility,omitempty"`
	AllowedTools  string            `json:"allowedTools,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	Extra         map[string]any    `json:"extra,omitempty"` // Claude Code 拡張など、上記以外のキー
}

type EdgeKind string   // "requires" | "related" | "file-ref" | "mention"
type Resolution string // "resolved" | "missing" | "ambiguous"

// Edge は依存 1 本。宣言は名前で書かれるので、解決前の名前も残す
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

type Location struct {
	File   string `json:"file"`
	Line   int    `json:"line"`   // 1 始まり。0 はファイル全体（ADR-0012）
	Column int    `json:"column"` // 1 始まり。0 はファイル全体
}

type Diagnostic struct {
	RuleID   string     `json:"ruleId"`            // "E003" など
	Severity string     `json:"severity"`          // "error" | "warn" | "info"
	SkillID  string     `json:"skillId,omitempty"` // 探索エラーなど SKILL に属さないものは空
	Message  string     `json:"message"`
	Location *Location  `json:"location,omitempty"`
	Related  []Location `json:"related,omitempty"` // 循環グループの他メンバーなど
	Fixable  bool       `json:"fixable"`
}

type IndexSnapshot struct {
	SchemaVersion int          `json:"schemaVersion"`
	Skills        []Skill      `json:"skills"`
	Edges         []Edge       `json:"edges"`
	Diagnostics   []Diagnostic `json:"diagnostics"`
}
```

`file-ref` エッジ（3 章）は、他の SKILL のファイルへのリンクから作る推論エッジで、`Origin` は `inferred`、`Resolution` は `resolved` とする。

- 本数：リンクを書いた SKILL と相手の SKILL の組ごとに 1 本にまとめ、`Location` は最初に書かれたリンクの位置にする。並びは `FromID`、相手の ID の昇順（PR #24 の D1。リンクごとに 1 本とする案は、GUI で同じ組の線が重なり、両側の宣言を 1 本に統合する `related`（4.2）ともそろわないため採らない）
- `ToName` と `Confidence`：`ToName` は相手の SKILL の `name`（frontmatter）、`Confidence` は空にする。`Confidence` は言及の推論（4.4）の信頼度を表すもので、`file-ref` はパスの解決で相手が決まるため持たない（PR #24 の D2。`ToName` をディレクトリ名にする案は、宣言・表示に使う `name` とずれるため、`Confidence` を `high` にする案は、`mention` の信頼度と意味が混ざるため採らない）

`metadata` はいったん `any` として読み、文字列→文字列であることを検証してから `map[string]string` に入れる（違反は E009）。

## 9. GUI：依存グラフビューア（F-09・F-16）

**起動と構成**

- `musubi ui [--port 7777] [--watch]` で localhost にサーバーを立て、ブラウザを開く
- CLI に同梱した静的 SPA ＋ 2 本の API だけで構成する
  - `GET /api/index` … `IndexSnapshot`（`musubi graph --format json` と同一）
  - `GET /api/events` … SSE。`--watch` 時に再解析の完了を通知
- 解析ロジックは持たない。表示とフィルタだけを担当する

**セキュリティ（NFR-04）**

- `127.0.0.1` に明示的にバインドする（`0.0.0.0` や名前解決に任せない）
- `Host` ヘッダーが `127.0.0.1:<port>` か `localhost:<port>` 以外なら拒否する（DNS リバインディング対策）
- CORS ヘッダーは出さない
- API は GET のみ。書き込み API は作らない
- SSE の同時接続数に上限を設け、ファイル監視はサーバー全体で 1 つにする

**watch の仕様**

- 監視対象：探索ルート配下と `.musubi/config.toml`。`.gitignore` の除外対象は監視しない
- 変更が止んでから少し待って（目安 300 ms）再解析し、連続した保存をまとめる
- 再解析は毎回全体をやり直す
- 再解析が終わったら SSE で新しい Snapshot の番号を通知し、GUI は `/api/index` を取り直す

**画面レイアウト**

| 領域 | 内容 |
| --- | --- |
| 左ペイン | SKILL 一覧。検索、フィルタ（診断あり／孤立／循環） |
| 中央 | 依存グラフ |
| 右ペイン | 選択中 SKILL の詳細：frontmatter、依存・被依存、診断、「エディタで開く」（`vscode://` / `cursor://` リンク）。開くエディタは `[ui].editor` で選べ、既定は VS Code |

**グラフの表現**

- ノード＝SKILL。色＝状態（ok / warn / error）、大きさ＝行数またはトークン概算
- エッジ＝線種で種別を区別：実線 `requires`、破線 `related`、点線 推論（`file-ref` / `mention`）
- 循環に含まれるノードとエッジは赤で強調

**操作**

- v0.3：ノードとエッジの表示、選択、上流・下流のハイライト（深さ指定可）、エッジ種別・推論の表示切替、フィルタ
- 後から追加：レイアウト切替（階層 dagre／力学モデル）、PNG / SVG 書き出し

**ライブラリ：** Cytoscape.js ＋ dagre。閲覧専用でノード数が増えても扱いやすい。React Flow は UI のカスタム性が高いが、今回の用途では不要。

**GUI を使わない手段：** `musubi graph --format mermaid` の出力を README や PR 本文に貼れば GitHub 上で図として表示される。

## 10. 将来拡張への備え

**サービスとプロファイル（F-17）：** 「どのサービスの SKILL か」と「どの仕様で検証するか」は 1 対 1 ではないので分けて持つ。

- Service：Claude Code / Kiro / Codex など。配置場所と探索方法を決める
- Profile：Agent Skills 標準 / Claude Code 拡張など。許可する frontmatter キーと検証規則を決める

v1 では Service は Claude Code だけなので設定には出さない。ただし、コアが Claude Code 固有の情報（`.claude/skills` というパスや拡張キー）を直接参照しないよう、それらは `internal/adapters/claude/` にまとめておく。

**ロックファイル（F-15）：** v1 では不要。外部 SKILL の取り込みを入れる段階で `skills.lock`（取得元・コミット・ハッシュ）を導入する。

## 11. リポジトリ構成

**ツール本体のリポジトリ**

```
musubi/
├── go.mod
├── cmd/musubi/
│   └── main.go             # エントリポイント
├── internal/
│   ├── cli/                # 引数解析とコマンド定義だけ（cobra 想定）。ロジックは持たない
│   │   ├── commands/       # list.go, show.go, lint.go, deps.go, graph.go, new.go, rename.go, rm.go, ui.go
│   │   └── render/         # 表・ツリー・色付けの表示部品
│   ├── core/
│   │   ├── config/         # .musubi/config.toml の読み込みと既定値
│   │   ├── scanner/        # ルート走査、.gitignore 尊重
│   │   ├── parser/
│   │   │   ├── frontmatter.go  # YAML 解析、deps.* キーの取り出し
│   │   │   └── markdown.go     # Markdown AST（goldmark 想定）からリンク・言及を抽出
│   │   ├── resolver/       # リンクの分類・正規化・SKILL 境界の判定
│   │   ├── index/          # IndexSnapshot の構築（全コマンド共通の入口）
│   │   └── graph/          # 隣接リスト、循環検出（強連結成分）、到達性
│   ├── analyzers/          # dependency.go, reference.go, inference.go（診断は作らない）
│   ├── rules/              # lint ルール。1 ルール 1 ファイル（e001.go, w004.go …）
│   ├── adapters/claude/    # Claude Code 固有の情報（探索パス、拡張キー）
│   ├── export/             # mermaid.go, dot.go, json.go, sarif.go
│   └── server/             # ui 用の HTTP + SSE（localhost 限定）
├── web/                    # GUI の SPA（Vite + Cytoscape.js）。ビルド成果物を go:embed でバイナリに同梱
├── schemas/
│   └── index.schema.json   # JSON 出力の契約。Go の構造体と GUI 側の TS 型の両方がこれに従う
├── templates/default/      # musubi new の既定雛形（go:embed で同梱）
└── testdata/               # 正常・異常パターンの SKILL を置いた小さなリポジトリ群
    └── script/             # E2E テストのシナリオ（testscript の txtar。ADR-0010）
```

**導入先リポジトリ（init 後）**

```
your-repo/
├── .musubi/
│   ├── config.toml                 # 設定（init で生成。コミットする）
│   ├── templates/                  # （任意）リポジトリ独自の雛形。コミットする
│   └── backup/                     # rename / rm の退避先（init で .gitignore に追加）
├── .claude/skills/
│   ├── repo-conventions/
│   │   └── SKILL.md                # 依存なしの基盤 SKILL
│   └── api-review/
│       ├── SKILL.md                # metadata.deps.requires: "repo-conventions"
│       └── references/
│           └── checklist.md
└── .github/workflows/skills.yml    # musubi lint --format sarif を PR で実行
```

## 12. 設計判断の記録

（2026-11-21、11-22、11-29、11-30、12-05、12-06、12-09、12-30 に追加）

決定済み事項の索引。2026-11-22 以降の判断は ADR（[docs/adr/](../adr/README.md)）に背景・比較した案・影響を記録し、この表には 1 行の要約と ADR へのリンクを書く（[ADR-0001](../adr/0001-record-decisions-as-adr.md)）。

| 論点 | 決定 |
| --- | --- |
| 実装言語 | Go |
| ツール名 | musubi（結び）。バイナリ名・Go モジュール名・`.musubi/` フォルダ名をそろえる。公開前に GitHub・pkg.go.dev・Homebrew・npm で同名が無いか確認する |
| 対象 | Claude Code の SKILL のみ。リポジトリ内の `.claude/skills/` に限り、設定もリポジトリ単位 |
| 探索ルートの数 | `.claude/skills/` の 1 つに固定。`roots` 設定は持たず、`--root` はテスト用に 1 つだけ上書きできる。ID は将来のために持ち続ける |
| 依存宣言の書き方 | `metadata` 直下のフラットキー。接頭辞は `deps.`（`deps.requires` / `deps.related` / `deps.ignore`）で、ツール名から切り離す |
| リストの区切り文字 | カンマ（依存宣言・CLI 引数とも） |
| 設定ファイル | `.musubi/config.toml`（雛形・退避先と同じフォルダ。`--config` で変更可） |
| frontmatter プロファイルの既定 | `claude-code` |
| `--max-warnings` の既定 | 無制限 |
| GUI の置き場所 | localhost のブラウザ（`musubi ui`） |
| GUI の範囲 | v1.0 までは閲覧専用で、書き込み API は作らない。v1.0 の後に見直す |
| 「エディタで開く」リンク | `[ui].editor` で選べる。既定は VS Code |
| 外部取り込み（F-15） | 「将来」のままで、今は設計しない。当面はルート直下のシンボリックリンクと git submodule で取り込む |
| リポジトリ外へのリンク | `[symlinks].allowed_targets` に書いたリンク先は W007 を出さない |
| ブランチ運用 | Git Flow（`main` / `develop` / `feature/*` / `fix/*` / `release/*` / `hotfix/*`）。PR の既定のマージ先は `develop` だが必須ではなく、マージが完了できることを確認する |
| 静的解析 | `golangci-lint` を必須にする（設定は `.golangci.yml`） |
| 設計判断の記録方法 | ADR（`docs/adr/`）を正とし、この表は索引にする（[ADR-0001](../adr/0001-record-decisions-as-adr.md)） |
| YAML ライブラリ | `github.com/goccy/go-yaml`（[ADR-0002](../adr/0002-yaml-library.md)） |
| TOML ライブラリ | `github.com/BurntSushi/toml`。未知キーは終了コード 2（[ADR-0003](../adr/0003-toml-library.md)） |
| Go のバージョン | 最新の安定版。CI は go.mod に合わせる（[ADR-0004](../adr/0004-go-version.md)） |
| CI | GitHub Actions、PR ごとに ubuntu / macos / windows で build・vet・golangci-lint・test・govulncheck・`go mod tidy` 差分確認（[ADR-0005](../adr/0005-ci-github-actions.md)） |
| 依存方向の強制 | golangci-lint の depguard でレイヤー間の import を制限（[ADR-0006](../adr/0006-depguard-layer-rules.md)） |
| `init` が生成する `[lint.rules]` | 7 章の例の 2 行はコメントにして生成し、既定値（上書きなし）にする（[ADR-0007](../adr/0007-init-lint-rules-commented.md)） |
| `--config` のファイルが無いとき | 終了コード 2。既定の場所に無い場合だけ既定値で動く（[ADR-0008](../adr/0008-missing-config-flag-file.md)） |
| 実行時エラーの終了コード | 1（I/O の失敗など）。2 は使い方の誤りと設定エラーに限る（[ADR-0009](../adr/0009-runtime-error-exit-code.md)） |
| E2E テスト | testscript（`github.com/rogpeppe/go-internal`）で、ユースケースだけを `testdata/script/*.txtar` に書く（[ADR-0010](../adr/0010-e2e-testscript.md)） |
| `--no-ignore` の置き場所 | 探索するコマンド（`lint` など）のオプションにし、共通オプションにはしない（[ADR-0011](../adr/0011-no-ignore-lint-option.md)） |
| ファイル全体に対する診断の位置 | `line`・`column` を 0 にする（[ADR-0012](../adr/0012-whole-file-location.md)） |
| 診断の並び順 | 重大度 → ルール ID → 位置 → SKILL → メッセージ。Rules 層で並べ、出力側では並べ替えない（[ADR-0013](../adr/0013-diagnostic-order.md)） |
| 探索ルートが無いとき | SKILL 0 件として扱い、`lint` は終了コード 0（[ADR-0014](../adr/0014-missing-skills-root.md)） |
| `allowed_targets` の書き方 | 相対パスはリポジトリのルートから解決し、そのパスと配下を許可する。glob と `~` は展開しない（[ADR-0015](../adr/0015-allowed-targets-paths.md)） |
| リポジトリの範囲 | `.git` を持つ最も近い祖先。無ければ探索ルート（[ADR-0016](../adr/0016-repository-root.md)） |
| 二重検出の表示 | 除いたものは `--verbose` のとき stderr に 1 行ずつ出す。実装は後続の PR（[ADR-0017](../adr/0017-verbose-duplicates.md)） |
| 文字列でない name・description | name は E002、description は E006 で出す（[ADR-0019](../adr/0019-non-string-name-description.md)） |
| frontmatter の構造の誤り | キーの重複とマップでないものは E001。空の frontmatter はキーの無いマップとして E002・E006（[ADR-0020](../adr/0020-frontmatter-structure-errors.md)） |
| frontmatter の診断の位置 | 無ければファイル全体（行・列 0）。閉じていない・キーが無ければ 1 行 1 列。値が null ならキーの位置（[ADR-0021](../adr/0021-frontmatter-diagnostic-location.md)） |
| E005 の件数 | 同じ name のまとまりごとに 1 件。主位置は ID 最小の SKILL、他は関連位置（[ADR-0022](../adr/0022-e005-per-group.md)） |
| 空白だけの description | 空とみなして E006（[ADR-0023](../adr/0023-blank-description.md)） |
| E001 のメッセージ | YAML ライブラリの説明を英語のまま括弧で付ける（[ADR-0024](../adr/0024-e001-yaml-error-message.md)） |
| E002 の件数 | SKILL ごとに、決まった順で最初に見つかった違反 1 件だけ（[ADR-0025](../adr/0025-e002-first-violation.md)） |
| 二重検出で全部がリンクのとき | 探索ルートからの相対パスの昇順で最初のものを残す（[ADR-0018](../adr/0018-duplicate-all-links.md)） |
| claude-code プロファイルの許可キー | requirements.md 3 章の表を正とする（Agent Skills 仕様の 6 キーと Claude Code の拡張キー 14 個）（[ADR-0026](../adr/0026-claude-code-profile-keys.md)） |
| `[frontmatter].extra_keys` | v0.1 で W003 に反映する。claude-code プロファイルの許可キーに足し、最上位のキーだけを大文字小文字を区別して照合する（[ADR-0027](../adr/0027-extra-keys-in-v01.md)） |
| v0.1 の `[frontmatter].profile` | 値によらず claude-code の許可キーで検証する。切り替えは後の PR（[ADR-0028](../adr/0028-profile-fixed-claude-code-in-v01.md)） |
| 判断の記録先 | 中身で ADR・requirements.md・design.md・計画・記録しないに振り分け、ADR は版をまたぐ設計判断に限る。迷ったら ADR 以外を推奨にする（[ADR-0029](../adr/0029-record-destination-by-content.md)） |
| 実装中に出た細部の決め方 | 仕様の空白で後から変えやすいものは推奨案で確定し、仕様に書いて PR で報告する。外部への約束・安全性・計画に関わるものは人間が決める（[ADR-0030](../adr/0030-settle-reversible-details.md)） |
