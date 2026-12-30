"""hook のテスト。実行: python3 -m unittest discover -s .claude/hooks/tests"""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

HOOKS = Path(__file__).resolve().parent.parent


def git(cwd, *args):
    subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@example.com", *args],
                   cwd=cwd, check=True, capture_output=True)


class HookCase(unittest.TestCase):
    """一時的なリポジトリで hook を実行する。"""

    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.base = Path(os.path.realpath(tmp.name))
        self.repo, self.bin = self.base / "repo", self.base / "bin"
        self.repo.mkdir()
        self.bin.mkdir()
        git(self.repo, "init", "-q", "-b", "feature/x")
        git(self.repo, "commit", "-q", "--allow-empty", "-m", "init")
        (self.repo / "go.mod").write_text("module example\n")
        # 実物の go などが見えないように、PATH には bin だけを入れる
        (self.bin / "git").symlink_to(shutil.which("git"))
        self.fake("go")
        self.fake("golangci-lint")

    def fake(self, name, body="exit 0"):
        """検証コマンドの代わり。呼ばれた引数を calls に残す。"""
        path = self.bin / name
        path.write_text(f'#!/bin/sh\necho "{name} $*" >> "{self.base}/calls"\n{body}\n')
        path.chmod(0o755)

    def calls(self):
        path = self.base / "calls"
        return sorted(path.read_text().splitlines()) if path.exists() else []

    def hook(self, name, command, **extra):
        """止めたときの理由を返す。止めなければ空。"""
        env = {**os.environ, "CLAUDE_PROJECT_DIR": str(self.repo), "PATH": str(self.bin)}
        data = {"tool_input": {"command": command}, "cwd": str(self.repo), **extra}
        out = subprocess.run([sys.executable, str(HOOKS / name)], input=json.dumps(data),
                             env=env, capture_output=True, text=True, timeout=30)
        self.assertEqual((out.returncode, out.stderr), (0, ""))
        if not out.stdout:
            return ""
        result = json.loads(out.stdout)["hookSpecificOutput"]
        self.assertEqual(result["permissionDecision"], "deny")
        return result["permissionDecisionReason"]


class GuardBranch(HookCase):
    def check(self, command):
        return self.hook("guard-branch.py", command)

    def test_deny(self):
        for command in ("git push origin main", "git push origin HEAD:develop", "git push -f", "git push origin +x",
                        "git push origin HEAD:refs/heads/main", "cd /tmp\ngit push origin main",
                        "X=1 git push origin main", "if true; then git push origin main; fi",
                        "echo $(git push origin main)", "bash -c 'git push origin main'"):
            with self.subTest(command):
                self.assertTrue(self.check(command))

    def test_allow(self):
        for command in ("git push -u origin HEAD", "git commit -m 'git push origin main'", "git log main",
                        "git commit -F - <<'E'\ngit push origin main\nE", "echo 'a; git push origin main'"):
            with self.subTest(command):
                self.assertEqual(self.check(command), "")

    def test_protected_branch(self):
        git(self.repo, "switch", "-q", "-c", "develop")
        for command in ("git commit -m x", "git push", "git push origin HEAD", "git merge x"):
            with self.subTest(command):
                self.assertTrue(self.check(command))
        self.assertEqual(self.check("git switch -c feature/y"), "")


class VerifyBeforeCommit(HookCase):
    ALL = ["go build ./...", "go test ./...", "go vet ./...", "golangci-lint run --allow-parallel-runners"]

    def check(self, command):
        return self.hook("verify-before-commit.py", command)

    def test_runs_all_and_passes(self):
        for command in ("git commit -m x", "git add . && git commit -m x", "cd /tmp\ncd " + str(self.repo) + "\ngit push"):
            with self.subTest(command):
                (self.base / "calls").unlink(missing_ok=True)
                self.assertEqual(self.check(command), "")
                self.assertEqual(self.calls(), self.ALL)

    def test_failure_is_returned(self):
        self.fake("go", '[ "$1" = test ] || exit 0\necho "ok  	a"\necho "--- FAIL: TestX"\nexit 1')
        reason = self.check("git commit -m x")
        self.assertIn("go test ./...", reason)
        self.assertIn("--- FAIL: TestX", reason)
        self.assertNotIn("go vet", reason)
        self.assertNotIn("ok  ", reason)

    def test_missing_tool_is_a_failure(self):
        (self.bin / "golangci-lint").unlink()
        self.assertIn("実行できません", self.check("git commit -m x"))

    def test_not_a_target(self):
        other = self.base / "other"
        other.mkdir()
        git(other, "init", "-q")
        for command in ("git status", "echo git commit", "git log --grep 'git commit'",
                        "git push --dry-run", f"git -C {other} commit -m x"):
            with self.subTest(command):
                self.assertEqual(self.check(command), "")
        self.assertEqual(self.calls(), [])


class GuardReviewer(HookCase):
    def check(self, command, agent="reviewer"):
        return self.hook("guard-reviewer.py", command, agent_type=agent)

    def test_deny(self):
        for command in ("sed -i 's/a/b/' ac.md", "echo x >> ac.md", "echo x | tee ac.md", "rm go.mod", "cp /tmp/a go.mod",
                        "mkdir -p work && cd work && echo x > a", "python3 - <<'E'\nopen('ac.md','w').write('x')\nE",
                        "python3 -c \"open('ac.md', mode='a')\"", "git commit -m x", "git checkout -- .", "git stash",
                        "gofmt -w a.go", "golangci-lint run --fix", "go mod tidy", "gh pr comment 1 -b x",
                        "gh api -X PATCH repos/a/b/pulls/1", f"cd /tmp && echo x > {self.repo}/a", "echo x > $UNSET_VAR/a"):
            with self.subTest(command):
                self.assertIn("Output", self.check(command))

    def test_allow(self):
        for command in ("git diff origin/develop...HEAD | head -5", "go test ./... 2>&1 | tail -3", "go mod tidy -diff",
                        "ls x 2>/dev/null", "grep -n '>' go.mod", "sed -n 1,5p go.mod", "git stash list",
                        "gh pr checks 1", "gh api repos/a/b", "golangci-lint run", "git fetch",
                        "d=$(mktemp -d) && mkdir -p $d/a && printf x > \"$d/a/b\" && cd $d && echo y > c && rm c",
                        "d=$(mktemp -d -p /tmp/s) && for i in 1 2; do echo x > $d/$i; done",
                        "(cd /tmp && echo x > a); cat go.mod", "python3 -c 'print(open(\"go.mod\").read())'"):
            with self.subTest(command):
                self.assertEqual(self.check(command), "")

    def test_other_agents_are_free(self):
        self.assertEqual(self.check("echo x > ac.md", agent="go-dev"), "")
        self.assertEqual(self.hook("guard-reviewer.py", "echo x > ac.md"), "")


if __name__ == "__main__":
    unittest.main()
