package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

// TestMain は musubi をコマンドとして登録し、testscript のシナリオから実行できるようにする（ADR-0010）。
// バイナリを別にビルドせず、テストのバイナリ自身を musubi として起動する。
func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){
		"musubi": main,
	})
}

// TestE2E は testdata/script/*.txtar のユースケースを実行する（NFR-02、NFR-06）。
// 各シナリオは一時ディレクトリを作業ディレクトリとして動き、--root を使わない既定の探索を確かめる。
//
// 組み込みの条件に加えて、[unreadable]（chmod で読めないディレクトリを作れる。Windows と root では偽）を使える。
// シンボリックリンクを作るシナリオは、組み込みの [!symlink] で skip する。
func TestE2E(t *testing.T) {
	testscript.Run(t, testscript.Params{
		Dir: "../../testdata/script",
		Cmds: map[string]func(ts *testscript.TestScript, neg bool, args []string){
			"exitcode":  cmdExitCode,
			"mksymlink": cmdMkSymlink,
		},
		Condition: func(cond string) (bool, error) {
			switch cond {
			case "unreadable":
				return runtime.GOOS != "windows" && os.Geteuid() != 0, nil
			default:
				return false, errors.New("unknown condition " + cond)
			}
		},
	})
}

// cmdMkSymlink は「mksymlink <リンク> <リンク先>」として、シンボリックリンクを作る（txtar では表せないため。ADR-0010）。
// どちらのパスも作業ディレクトリからの相対で書き、リンクにはリンクのディレクトリからの相対パスを書き込む
// （共有 SKILL をリンクで置く実際の運用に合わせる）。リンク先は存在しなくてもよい（リンク切れを作れる）。
// リンクの親ディレクトリが無ければ作る。
func cmdMkSymlink(ts *testscript.TestScript, neg bool, args []string) {
	if neg {
		ts.Fatalf("unsupported: ! mksymlink")
	}
	if len(args) != 2 {
		ts.Fatalf("usage: mksymlink <link> <target>")
	}
	link, target := ts.MkAbs(args[0]), ts.MkAbs(args[1])
	ts.Check(os.MkdirAll(filepath.Dir(link), 0o755))
	rel, err := filepath.Rel(filepath.Dir(link), target)
	ts.Check(err)
	ts.Check(os.Symlink(rel, link))
}

// cmdExitCode は「exitcode <期待する終了コード> <コマンド> [引数...]」として、コマンドの終了コードを確かめる。
// exec の否定（! exec）は 0 以外であることしか確かめられないため、終了コード 1 と 2 を区別するのに使う（ADR-0009）。
// stdout と stderr は exec と同じく保存され、後続の stdout / stderr で検査できる。
func cmdExitCode(ts *testscript.TestScript, neg bool, args []string) {
	if neg {
		ts.Fatalf("unsupported: ! exitcode")
	}
	if len(args) < 2 {
		ts.Fatalf("usage: exitcode <code> <command> [args...]")
	}
	want, err := strconv.Atoi(args[0])
	if err != nil {
		ts.Fatalf("invalid exit code %q: %v", args[0], err)
	}
	got := 0
	if err := ts.Exec(args[1], args[2:]...); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			ts.Fatalf("exec %s: %v", args[1], err)
		}
		got = ee.ExitCode()
	}
	if got != want {
		ts.Fatalf("exit code = %d, want %d", got, want)
	}
}
