package commands

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/ryotasato0627/musubi/internal/adapters/claude"
	"github.com/ryotasato0627/musubi/internal/cli/render"
	"github.com/ryotasato0627/musubi/internal/core/config"
	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/scanner"
	"github.com/ryotasato0627/musubi/internal/rules"
)

// ErrLintFailed は lint で error の診断が 1 件以上あったことを表す。終了コードは 1（design.md 5.1）。
// 診断と要約は出力済みなので、呼び出し側はメッセージを重ねて表示しない。
var ErrLintFailed = errors.New("lint で error が見つかりました")

// NewLintCommand は musubi lint（F-04）を作る。root は --root の値を、cfg は実行前に読み込んだ設定を指す。
func NewLintCommand(root *string, cfg *config.Config) *cobra.Command {
	var noIgnore bool
	cmd := &cobra.Command{
		Use:   "lint",
		Short: "SKILL を検証する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			snap, err := buildSnapshot(*root, scanner.Options{
				SkillFile:      claude.SkillFile,
				NoIgnore:       noIgnore,
				AllowedTargets: cfg.Symlinks.AllowedTargets,
			}, ruleOptions(cfg))
			if err != nil {
				return err
			}
			if err := render.Diagnostics(cmd.OutOrStdout(), snap); err != nil {
				return err
			}
			return lintResult(snap)
		},
	}
	cmd.Flags().BoolVar(&noIgnore, "no-ignore", false, ".gitignore と .git/info/exclude を無視して探索する")
	return cmd
}

// buildSnapshot は探索ルートを走査し、検証ルールを適用した IndexSnapshot を作る。
// root が空なら Claude Code の探索ルート（.claude/skills）を使う。
func buildSnapshot(root string, opts scanner.Options, ropts rules.Options) (index.IndexSnapshot, error) {
	if root == "" {
		root = claude.SkillsRoot
	}
	res, err := scanner.Scan(root, opts)
	if err != nil {
		return index.IndexSnapshot{}, err
	}
	return rules.Snapshot(index.Build(res), ropts), nil
}

// ruleOptions は設定のうち検証ルールが使う値を rules.Options にする。
func ruleOptions(cfg *config.Config) rules.Options {
	return rules.Options{ExtraKeys: cfg.Frontmatter.ExtraKeys}
}

// lintResult は error の診断が 1 件でもあれば ErrLintFailed を返す。warning と info だけなら成功。
func lintResult(snap index.IndexSnapshot) error {
	for _, d := range snap.Diagnostics {
		if d.Severity == index.SeverityError {
			return ErrLintFailed
		}
	}
	return nil
}
