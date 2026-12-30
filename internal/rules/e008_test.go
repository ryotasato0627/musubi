package rules

import (
	"fmt"
	"io/fs"
	"reflect"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
	"github.com/ryotasato0627/musubi/internal/core/scanner"
)

func TestE008_ScanErrors(t *testing.T) {
	tests := []struct {
		name string
		errs []index.ScanError
		want []Finding
	}{
		{name: "no scan errors", errs: nil, want: []Finding{}},
		{
			name: "each kind",
			errs: []index.ScanError{
				{File: "r/locked", Kind: scanner.ErrUnreadable, Err: &fs.PathError{Op: "open", Path: "r/locked", Err: fs.ErrPermission}},
				{File: "r/wrapped", Kind: scanner.ErrUnreadable, Err: fmt.Errorf("wrapped: %w", &fs.PathError{Op: "open", Path: "x", Err: fs.ErrPermission})},
				{File: "r/plain", Kind: scanner.ErrUnreadable, Err: fmt.Errorf("boom")},
				{File: "r/nil", Kind: scanner.ErrUnreadable},
				{File: "r/gone", Kind: scanner.ErrBrokenLink},
				{File: "r", Kind: scanner.ErrNotDirectory},
			},
			want: []Finding{
				{Message: "読み込めません（permission denied）", Location: &index.Location{File: "r/locked"}},
				{Message: "読み込めません（permission denied）", Location: &index.Location{File: "r/wrapped"}},
				{Message: "読み込めません（boom）", Location: &index.Location{File: "r/plain"}},
				{Message: "読み込めません（不明なエラー）", Location: &index.Location{File: "r/nil"}},
				{Message: "シンボリックリンクのリンク先がありません", Location: &index.Location{File: "r/gone"}},
				{Message: "探索ルートがディレクトリではありません", Location: &index.Location{File: "r"}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkE008(Input{Index: &index.Index{ScanErrors: tt.errs}})
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("checkE008 = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// E008 は error で、SKILL に属さない（requirements.md 7 章）。
func TestE008_Snapshot(t *testing.T) {
	snap := Snapshot(&index.Index{ScanErrors: []index.ScanError{{File: "r/gone", Kind: scanner.ErrBrokenLink}}}, Options{})
	if len(snap.Diagnostics) != 1 {
		t.Fatalf("Diagnostics = %+v, want 1", snap.Diagnostics)
	}
	d := snap.Diagnostics[0]
	if d.RuleID != "E008" || d.Severity != index.SeverityError || d.SkillID != "" || d.Location.Line != 0 {
		t.Errorf("diagnostic = %+v", d)
	}
}
