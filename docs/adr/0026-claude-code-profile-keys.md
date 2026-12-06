# ADR-0026: claude-code プロファイルの許可キーの一覧を requirements.md に表で載せ、正とする

- 状態: 承認
- 日付: 2026-12-06
- 決定者: ryotasato0627（PR #15 のコメント、D1: 案 A）
- 関連: W003、docs/plans/v0.1.md の PR-18、PR #15（https://github.com/ryotasato0627/musubi/pull/15#issuecomment-7449182865）、design.md 7 章（`[frontmatter].profile`・`extra_keys`）

## 背景

W003 は「許可リスト外の frontmatter キー」を warn にするルールだが、requirements.md・design.md には設定項目（`profile = "claude-code" | "agentskills"` と `extra_keys`）しかなく、claude-code プロファイルで許可するキーの一覧がどこにも書かれていない。

PR-18 の実装では、`internal/adapters/claude/frontmatter.go` に次の 20 キーを置いた。

- Agent Skills 仕様の 6 キー：`name` `description` `license` `compatibility` `metadata` `allowed-tools`
- Claude Code の拡張キー 14 個：`when_to_use` `argument-hint` `arguments` `disable-model-invocation` `user-invocable` `disallowed-tools` `model` `effort` `context` `agent` `background` `hooks` `paths` `shell`

拡張キーは Claude Code の Skills ドキュメント（code.claude.com/docs/en/skills）の要約から取ったもので、公式ドキュメントと 1 件ずつ照合していない（推測を含む）。一覧を正とする場所が決まっていないので、どれが正しいかを確かめる基準も無い。

## 検討した案

### 案 A: 一覧を requirements.md 3 章に表で載せ、正とする

- 概要: キー・出典（Agent Skills 仕様 / Claude Code）・出典の URL と確認日を表にする。コードはこの表に合わせる
- 良い点: レビューで仕様とコードを突き合わせられる。Claude Code 側でキーが増えたときに、どこを直すかが明確
- 悪い点: 外部の仕様が変わるたびに docs とコードの両方を直す

### 案 B: 一覧はコード（`internal/adapters/claude`）を正とし、design.md から参照する

- 概要: docs には「許可キーは adapters/claude に置く」とだけ書く
- 良い点: 二重管理にならない
- 悪い点: 要件（何を W003 にするか）がコードにしか無く、レビューの基準にならない。docs を正とするプロジェクトの方針（`.claude/rules/project.md`）に合わない

### 案 C: Agent Skills 仕様の 6 キーだけを許可し、拡張キーは `extra_keys` で各自許可させる

- 概要: claude-code プロファイルは agentskills と同じ集合にする
- 良い点: 一覧が外部仕様の 1 か所だけに従うので保守が少ない
- 悪い点: Claude Code の正当なキー（`disable-model-invocation` など）が W003 になり、プロファイルを分けた意味が無くなる。`extra_keys` は v0.1 で未実装

## 決定

案 A を採る。W003 の基準を docs に置けば、レビューで公式ドキュメントと照合できるため。

承認にあわせて、Claude Code の Skills ドキュメント（https://code.claude.com/docs/en/skills の Frontmatter reference、2026-12-06 確認）と照合した。ドキュメントにある frontmatter キーは 20 個で、背景の 20 キーと過不足なく一致した（綴りも一致。`when_to_use` だけがアンダースコア）。同じページには、Claude Code 以外（claude.ai へのアップロード、Skills API）が受け付けるのは `name` `description` `license` `compatibility` `metadata` `allowed-tools` の 6 キーだけと書かれており、これを Agent Skills 仕様の 6 キーとして扱う。

## 影響

- 承認されたら requirements.md 3 章に表を追加し、`internal/adapters/claude/frontmatter.go` をその表に合わせる
- Claude Code の Skills ドキュメントでキーが増減したら、表とコードを同じ PR で更新する
- 見直す条件: Claude Code が許可キーの一覧を機械可読な形（スキーマなど）で公開した場合
