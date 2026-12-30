#!/usr/bin/env python3
"""PreToolUse(Bash) hook: main / develop への直接コミット・push と force push を止める。

.claude/rules/git-workflow.md の「main / develop に直接コミット・push しない。force push しない」を機械的に守らせる。
"""
import subprocess
import sys

sys.dont_write_bytecode = True
import hookio  # noqa: E402
import shellcmd  # noqa: E402

PROTECTED = {"main", "develop"}


def current_branch(cwd):
    try:
        out = subprocess.run(["git", "branch", "--show-current"],
                             cwd=cwd or None, capture_output=True, text=True, timeout=5)
        return out.stdout.strip()
    except (OSError, ValueError, subprocess.SubprocessError):
        return ""


def main():
    data = hookio.read()
    command = (data.get("tool_input") or {}).get("command") or ""
    for cmd in shellcmd.parse(command, data.get("cwd") or ""):
        call = shellcmd.git_call(cmd)
        if not call:
            continue
        sub, args, cwd = call
        if sub == "push":
            if any(a == "-f" or a.startswith(("--force", "+")) for a in args):
                hookio.deny("force push は禁止です（.claude/rules/git-workflow.md）。コンフリクトはマージ先を取り込んで解消してください")
            targets = [a.split(":")[-1].removeprefix("refs/heads/") for a in args if not a.startswith("-")][1:]
            if PROTECTED & set(targets):
                hookio.deny("main / develop への直接 push は禁止です。feature/* から PR を作ってください（.claude/rules/git-workflow.md）")
            branch = current_branch(cwd)
            if branch in PROTECTED and (not targets or "HEAD" in targets):
                hookio.deny(f"{branch} ブランチからの push は禁止です（.claude/rules/git-workflow.md）")
        elif sub in ("commit", "merge", "cherry-pick", "revert"):
            branch = current_branch(cwd)
            if branch in PROTECTED:
                hookio.deny(f"{branch} ブランチへの直接 {sub} は禁止です。develop から feature/* を切ってください（.claude/rules/git-workflow.md）")


if __name__ == "__main__":
    main()
