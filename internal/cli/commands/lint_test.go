package commands

import (
	"errors"
	"testing"

	"github.com/ryotasato0627/musubi/internal/core/index"
)

// error が 1 件でもあれば失敗、warning と info だけなら成功（requirements.md 7 章）。
func TestF04_LintResult(t *testing.T) {
	tests := []struct {
		name  string
		diags []index.Diagnostic
		want  error
	}{
		{name: "no diagnostics", diags: []index.Diagnostic{}, want: nil},
		{name: "warn and info only", diags: []index.Diagnostic{{Severity: index.SeverityWarn}, {Severity: index.SeverityInfo}}, want: nil},
		{name: "one error", diags: []index.Diagnostic{{Severity: index.SeverityWarn}, {Severity: index.SeverityError}}, want: ErrLintFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lintResult(index.IndexSnapshot{Diagnostics: tt.diags}); !errors.Is(got, tt.want) || (tt.want == nil && got != nil) {
				t.Errorf("lintResult = %v, want %v", got, tt.want)
			}
		})
	}
}
