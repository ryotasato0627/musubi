#!/usr/bin/env python3
"""PreToolUse(Bash) hook: reviewer がリポジトリの中を書き換えるコマンドを止める。

.claude/agents/reviewer.md の「ファイルを書かない」を機械的に守らせる。reviewer は検証のために Bash が要るので、
Bash ごと外さずに書き込みだけを止める。リポジトリの外（/tmp など）に作る検証用のファイルは止めない。
スクリプトを経由した書き込みまでは追えない（うっかりを止めるためのもの）。
"""
import os
import re
import sys

sys.dont_write_bytecode = True
import hookio  # noqa: E402
import shellcmd  # noqa: E402

HOW = ("reviewer はリポジトリの中を書き換えません（.claude/agents/reviewer.md の「ファイルを書かない」）。"
       "ac.md と review の内容は Output として返してください（保存は呼び出し元が行います）。"
       "検証用のファイルが要るときは、リポジトリの外（mktemp -d）に絶対パスで作ってください。")

# 引数のパスがすべて書き込み先になるコマンド
WRITERS = {"rm", "rmdir", "mv", "touch", "mkdir", "tee", "truncate", "chmod", "chown", "patch", "unlink"}
# 最後の引数だけが書き込み先になるコマンド
COPIERS = {"cp", "ln", "install", "rsync"}
GIT_WRITES = {"add", "am", "apply", "checkout", "cherry-pick", "clean", "commit", "merge", "mv", "pull", "push",
              "rebase", "reset", "restore", "revert", "rm", "stash", "switch", "tag", "update-ref", "worktree"}
GH_READS = {"view", "list", "diff", "checks", "status", "watch"}
SCRIPT_WRITE = re.compile(
    r"open\([^)]*,\s*(mode\s*=\s*)?['\"][^'\"]*[wax+]|\.write_(text|bytes)\(|writeFile|appendFile|"
    r"os\.(remove|unlink|rename|replace|mkdir|makedirs)\(|shutil\.|\.(unlink|rename|mkdir|touch)\(")


def inside(root, path):
    """path が root の中か。場所が分からないものは中とみなす。"""
    if path.startswith(shellcmd.UNKNOWN):
        return True
    real, root = os.path.realpath(path.replace(shellcmd.UNKNOWN, "_")), os.path.realpath(root)
    return real == root or real.startswith(root + os.sep)


def violation(cmd, root):
    """書き換えにあたるならその説明を、あたらなければ空を返す。"""
    def hits(arg):
        if arg.startswith(shellcmd.UNKNOWN):
            return True
        return arg not in ("/dev/null", "/dev/stderr", "/dev/stdout") and inside(root, cmd.path(arg))

    for w in cmd.writes:
        if hits(w):
            return "リダイレクトによる書き込み"
    if not cmd.args:
        return ""
    name, args = os.path.basename(cmd.args[0]), cmd.args[1:]
    here = inside(root, cmd.cwd)
    operands = [a for a in args if not a.startswith("-")]

    call = shellcmd.git_call(cmd)
    if call:
        sub, rest, cwd = call
        read_only = (sub == "stash" and rest[:1] in (["list"], ["show"])) or \
                    (sub == "worktree" and rest[:1] == ["list"]) or (sub == "tag" and (not rest or "-l" in rest))
        return f"git {sub}" if sub in GIT_WRITES and not read_only and inside(root, cwd) else ""
    if name == "gh":
        if args[:1] == ["api"]:
            text = " ".join(args)
            if re.search(r"(^|\s)(-X|--method)[ =]?(POST|PATCH|PUT|DELETE)", text) or "mutation" in text:
                return "gh api による変更"
        elif len(args) > 1 and args[1] not in GH_READS:
            return f"gh {args[0]} {args[1]}"
        return ""
    if name in ("sed", "perl"):
        if any(re.match(r"--in-place|-[a-zA-Z]*i", a) for a in args) and any(hits(a) for a in operands):
            return f"{name} -i"
        return ""
    if name in WRITERS and any(hits(a) for a in operands):
        return name
    if name in COPIERS and operands and hits(operands[-1]):
        return name
    if name == "find" and here and ("-delete" in args or "-exec" in args and "rm" in args):
        return "find による削除"
    if name == "gofmt" and "-w" in args and any(hits(a) for a in operands):
        return "gofmt -w"
    if name == "golangci-lint" and here and ("--fix" in args or args[:1] == ["fmt"]):
        return "golangci-lint による書き換え"
    if name == "go" and here:
        if args[:1] in (["get"], ["generate"], ["fmt"], ["fix"]) or \
                (args[:2] == ["mod", "tidy"] and "-diff" not in args):
            return "go " + " ".join(args[:2])
    if re.fullmatch(r"python3?|node|ruby", name):
        script = cmd.stdin + "\n" + "\n".join(args)
        if SCRIPT_WRITE.search(script) and (here or root in script):
            return f"{name} のスクリプトによる書き込み"
    return ""


def main():
    data = hookio.read()
    if data.get("agent_type") != "reviewer":
        return
    root = os.environ.get("CLAUDE_PROJECT_DIR") or data.get("cwd") or ""
    for cmd in shellcmd.parse((data.get("tool_input") or {}).get("command") or "", data.get("cwd") or root):
        what = violation(cmd, root)
        if what:
            hookio.deny(f"{what} を止めました。{HOW}")


if __name__ == "__main__":
    main()
