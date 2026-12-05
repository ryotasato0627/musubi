# ADR-0020: キーの重複とマップでない frontmatter は E001、空の frontmatter は E002・E006 にする

- 状態: 承認
- 日付: 2026-12-05
- 決定者: ryotasato0627（PR #14 のレビュー、D2: 案 A）
- 関連: E001、E002、E006、F-06、docs/plans/v0.1.md の PR-4、PR #14（https://github.com/ryotasato0627/musubi/pull/14#issuecomment-7435486143）、ADR-0002

## 背景

E001 は「frontmatter が無い、または YAML として不正」だが、YAML のキー重複、トップレベルがマップでないもの（リストやスカラー）、`---` が 2 行だけの空の frontmatter をどう扱うかが決まっていなかった。

## 検討した案

### 案 A: キー重複とマップでないものは E001、空の frontmatter はキーの無いマップとみなす

- 概要: 構造として frontmatter と呼べないものは E001。空の frontmatter は正しいマップとして読み、`name` が無い E002 と `description` が無い E006 を出す
- 良い点: 空の frontmatter で利用者がまず足すべきキーが診断から分かる。goccy/go-yaml の重複キー検出をそのまま使える
- 悪い点: 空の frontmatter は 1 件の E001 でなく 2 件の診断になる

### 案 B: 空の frontmatter も E001 にする

- 概要: 中身の無い frontmatter は「無い」と同じに扱う
- 良い点: 診断が 1 件で済む
- 悪い点: YAML としては正しく、「無い」とも言えないので E001 の説明と食い違う

## 決定

案 A を採る。E001 は構文と構造の誤りに限り、キーの欠落はフィールドのルールで出す。

## 影響

- parser はキー重複とマップでないものを位置つきのエラーとして記録し、Rules 層が E001 に変換する（design.md 1 章）
- 見直す条件: 空の frontmatter の診断件数が利用者の混乱を招くと分かった場合
