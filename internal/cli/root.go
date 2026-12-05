// Package cli は musubi の引数解析とコマンド定義（cobra）を持つ。
// ロジックは持たず、core / analyzers / rules を呼び出して結果を表示するだけにする（design.md 1・5 章）。
package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/ryotasato0627/musubi/internal/cli/commands"
	"github.com/ryotasato0627/musubi/internal/core/config"
)

// 終了コード（design.md 5.1、NFR-06）。
const (
	// ExitOK は成功を表す。
	ExitOK = 0
	// ExitFailure は lint で error があったこと、または実行時エラー（I/O の失敗など）を表す（ADR-0009）。
	ExitFailure = 1
	// ExitUsage は使い方の誤り・設定エラーを表す。
	ExitUsage = 2
)

// usageError は引数・オプションの誤りを表す。終了コード 2 にする。
type usageError struct{ err error }

func (e *usageError) Error() string { return e.err.Error() }
func (e *usageError) Unwrap() error { return e.err }

// GlobalOptions は全コマンド共通のオプション（design.md 5.1）。
// --root は lint が使う。他の値を使う処理は各コマンドの実装で追加する。
type GlobalOptions struct {
	Config  string // --config: 設定ファイルのパス（既定は .musubi/config.toml）
	Root    string // --root: 探索ルートの上書き（テスト用に 1 つだけ）
	NoColor bool   // --no-color: 色を付けない
	Quiet   bool   // --quiet: 出力を減らす
	Verbose bool   // --verbose: 詳細を出力する
}

// NewRootCommand は musubi のルートコマンドを作る。
// opts には共通オプションの値が入る。cfg には、サブコマンドの実行前に読み込んだ設定が入る。
func NewRootCommand(version string, opts *GlobalOptions, cfg *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "musubi",
		Short:         "Claude Code の SKILL を管理し、依存関係を検証・可視化する",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
		// サブコマンドの実行前に設定ファイルを読み込む。ルート自身・help（ヘルプ表示）と
		// SkipConfigAnnotation を付けたコマンドは読み込まない。
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			if !cmd.HasParent() || cmd.Name() == "help" || cmd.Annotations[commands.SkipConfigAnnotation] != "" {
				return nil
			}
			loaded, err := config.Load(opts.Config)
			if err != nil {
				return err
			}
			*cfg = loaded
			return nil
		},
	}
	// design.md 5.1 に無い completion コマンドを自動で追加しない。
	cmd.CompletionOptions.DisableDefaultCmd = true
	// cobra 既定の --version は -v の短縮形を付けるため、--verbose と紛れないよう短縮形なしで定義する。
	cmd.Flags().Bool("version", false, "バージョンを表示する")

	pf := cmd.PersistentFlags()
	pf.StringVar(&opts.Config, "config", "", "設定ファイルのパス（既定は .musubi/config.toml）")
	pf.StringVar(&opts.Root, "root", "", "探索ルートを上書きする（テスト用。1 つだけ）")
	pf.BoolVar(&opts.NoColor, "no-color", false, "色を付けずに出力する")
	pf.BoolVar(&opts.Quiet, "quiet", false, "出力を減らす")
	pf.BoolVar(&opts.Verbose, "verbose", false, "詳細を出力する")

	cmd.AddCommand(commands.NewInitCommand(&opts.Config))
	cmd.AddCommand(commands.NewLintCommand(&opts.Root, cfg))
	markUsageErrors(cmd)
	return cmd
}

// markUsageErrors は、cmd とそのサブコマンドの引数・オプションの誤りを usageError で包む。
// cobra は誤りの種類を区別できる型で返さないため、検証する箇所で包んでおく。
// AddCommand の後に呼ぶ。
func markUsageErrors(cmd *cobra.Command) {
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &usageError{err: err}
	})
	var mark func(c *cobra.Command)
	mark = func(c *cobra.Command) {
		if args := c.Args; args != nil {
			c.Args = func(c *cobra.Command, a []string) error {
				if err := args(c, a); err != nil {
					return &usageError{err: err}
				}
				return nil
			}
		}
		for _, sub := range c.Commands() {
			mark(sub)
		}
	}
	mark(cmd)
}

// Run はコマンドを実行し、終了コードを返す。
func Run(version string, args []string, stdout, stderr io.Writer) int {
	var opts GlobalOptions
	var cfg config.Config
	cmd := NewRootCommand(version, &opts, &cfg)
	cmd.SetArgs(args)
	return execute(cmd, stdout, stderr)
}

// execute はコマンドを実行し、エラーを終了コードに変換する。
func execute(cmd *cobra.Command, stdout, stderr io.Writer) int {
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	err := cmd.Execute()
	if err == nil {
		return ExitOK
	}
	if !errors.Is(err, commands.ErrLintFailed) {
		_, _ = fmt.Fprintf(stderr, "musubi: %v\n", err)
	}
	return exitCode(err)
}

// exitCode はエラーを終了コードに振り分ける（design.md 5.1、ADR-0009）。
// 使い方の誤りと設定エラーは 2、それ以外（lint の error、I/O の失敗など）は 1。
func exitCode(err error) int {
	var ue *usageError
	var ce *config.Error
	switch {
	case errors.As(err, &ue), errors.As(err, &ce):
		return ExitUsage
	default:
		return ExitFailure
	}
}
