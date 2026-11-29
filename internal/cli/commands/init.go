package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ryotasato0627/musubi/internal/core/config"
)

// SkipConfigAnnotation を付けたコマンドは、実行前に設定ファイルを読み込まない。
// init は設定ファイルを作るコマンドなので、既存の設定が壊れていても動く必要がある。
const SkipConfigAnnotation = "musubi/skip-config"

// NewInitCommand は musubi init（F-18）を作る。configPath は --config の値を指す。
func NewInitCommand(configPath *string) *cobra.Command {
	return &cobra.Command{
		Use:         "init",
		Short:       ".musubi/config.toml を既定値で生成する",
		Args:        cobra.NoArgs,
		Annotations: map[string]string{SkipConfigAnnotation: "true"},
		RunE: func(cmd *cobra.Command, _ []string) error {
			res, err := config.Init(*configPath)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if res.ConfigCreated {
				_, _ = fmt.Fprintf(out, "%s を作成しました\n", res.ConfigPath)
			} else {
				_, _ = fmt.Fprintf(out, "%s は既にあるため上書きしません\n", res.ConfigPath)
			}
			if res.GitignoreUpdated {
				_, _ = fmt.Fprintf(out, "%s に %s を追加しました\n", config.GitignorePath, config.BackupIgnoreEntry)
			}
			return nil
		},
	}
}
