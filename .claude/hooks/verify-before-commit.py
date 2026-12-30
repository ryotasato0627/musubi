#!/usr/bin/env python3
"""PreToolUse(Bash) hook: git commit / git push の前に検証コマンドを実行し、失敗したら止める。

.claude/rules/git-workflow.md の「失敗したままコミット・push しない」を機械的に守らせる。
4 つは互いに依存しないので同時に実行する。
"""
import os
import subprocess
import sys
import time

sys.dont_write_bytecode = True
import hookio  # noqa: E402
import shellcmd  # noqa: E402

# git-workflow.md の「検証コマンド」と同じもの。
# --allow-parallel-runners は、別の golangci-lint が動いているだけで失敗しないようにするため
CHECKS = [
    ["go", "build", "./..."],
    ["go", "vet", "./..."],
    ["golangci-lint", "run", "--allow-parallel-runners"],
    ["go", "test", "./..."],
]
DEADLINE = 280  # 秒。settings.json の timeout より短くし、理由を返せるようにする
TAIL = 40  # 失敗したコマンドごとに返す行数


def git_path(cwd, *args):
    try:
        out = subprocess.run(["git", "rev-parse", "--path-format=absolute", *args],
                             cwd=cwd or None, capture_output=True, text=True, timeout=5)
        return os.path.realpath(out.stdout.strip()) if out.returncode == 0 else ""
    except (OSError, ValueError, subprocess.SubprocessError):
        return ""


def target(command, cwd):
    """検証する作業ツリーを返す。commit / push が無い、または別のリポジトリなら空。"""
    project = os.environ.get("CLAUDE_PROJECT_DIR") or cwd
    for cmd in shellcmd.parse(command, cwd):
        call = shellcmd.git_call(cmd)
        if not call or call[0] not in ("commit", "push") or "--dry-run" in call[1]:
            continue
        where = cwd if shellcmd.UNKNOWN in call[2] else call[2]
        common = git_path(where, "--git-common-dir")
        if common and common == git_path(project, "--git-common-dir"):
            return git_path(where, "--show-toplevel")
    return ""


def run(top):
    """検証コマンドを同時に実行し、失敗の説明を返す。"""
    started, failures = [], []
    for check in CHECKS:
        try:
            started.append((check, subprocess.Popen(check, cwd=top, stdout=subprocess.PIPE,
                                                    stderr=subprocess.STDOUT, text=True, errors="replace")))
        except OSError as e:
            failures.append(f"$ {' '.join(check)}\n実行できません: {e}")
    end = time.monotonic() + DEADLINE
    for check, proc in started:
        try:
            out, _ = proc.communicate(timeout=max(1, end - time.monotonic()))
        except subprocess.TimeoutExpired:
            proc.kill()
            failures.append(f"$ {' '.join(check)}\n{DEADLINE} 秒以内に終わりませんでした")
            continue
        if proc.returncode:
            lines = [l for l in out.splitlines() if not l.startswith("ok ") and "[no test files]" not in l]
            failures.append(f"$ {' '.join(check)}（終了コード {proc.returncode}）\n" + "\n".join(lines[-TAIL:]))
    return failures


def main():
    data = hookio.read()
    top = target((data.get("tool_input") or {}).get("command") or "", data.get("cwd") or "")
    if not top or not os.path.exists(os.path.join(top, "go.mod")):
        return
    failures = run(top)
    if failures:
        hookio.deny("検証コマンドが失敗したため、commit / push を止めました（.claude/rules/git-workflow.md）。"
                    "次の失敗を直してから、同じコマンドをもう一度実行してください。"
                    "この PR の変更と無関係で直せない場合は、回避せずに報告してください。\n\n" + "\n\n".join(failures))


if __name__ == "__main__":
    main()
