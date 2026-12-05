package render

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// Diagnostics は診断を表で書き出し、最後に件数の要約を 1 行書く（design.md 5.2）。
// 列は「重大度・ルール ID・対象・メッセージ」。対象は SKILL の名前、SKILL に属さない診断はファイルのパス。
// 並び順は snap.Diagnostics のまま（Rules 層で決定的に並べ済み）。
func Diagnostics(w io.Writer, snap index.IndexSnapshot) error {
	names := make(map[string]string, len(snap.Skills))
	for _, s := range snap.Skills {
		names[s.ID] = s.Name
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, d := range snap.Diagnostics {
		if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", d.Severity, d.RuleID, target(d, names), oneLine(d.Message)); err != nil {
			return err
		}
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, Summary(snap.Diagnostics))
	return err
}

// Summary は "1 error, 2 warnings" の形の要約を返す。info は 1 件以上あるときだけ付ける。
func Summary(diags []index.Diagnostic) string {
	var errs, warns, infos int
	for _, d := range diags {
		switch d.Severity {
		case index.SeverityError:
			errs++
		case index.SeverityWarn:
			warns++
		case index.SeverityInfo:
			infos++
		}
	}
	s := plural(errs, "error", "errors") + ", " + plural(warns, "warning", "warnings")
	if infos > 0 {
		s += ", " + plural(infos, "info", "infos")
	}
	return s
}

func target(d index.Diagnostic, names map[string]string) string {
	if d.SkillID != "" {
		if n, ok := names[d.SkillID]; ok && n != "" {
			return n
		}
		return d.SkillID
	}
	if d.Location != nil && d.Location.File != "" {
		if d.Location.Line > 0 {
			return fmt.Sprintf("%s:%d", d.Location.File, d.Location.Line)
		}
		return d.Location.File
	}
	return "-"
}

// oneLine は表の列が崩れないよう、改行とタブを空白にする。
func oneLine(s string) string {
	return strings.NewReplacer("\r\n", " ", "\n", " ", "\t", " ").Replace(s)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}
