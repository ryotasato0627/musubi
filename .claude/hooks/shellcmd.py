"""Bash ツールのコマンド文字列を、hook が判定できる単位に分ける共通部品。

シェルの完全な解釈はしない。引用符・ヒアドキュメント・改行・$(...) を区別し、cd と単純な変数代入を追う。
意図的な回避を防ぐものではなく、うっかりを止めるためのもの。
"""
import os
import re
from dataclasses import dataclass, field

UNKNOWN = "\0"  # 値が分からない展開（$x など）
_OPS = ("&&", "||", ";;", "|&", ";", "|", "&", "\n", "(", ")")
_REDIRECT = re.compile(r"(?:\d*|&)(<<<|<<-|<<|<>|>>|>\||>&|<&|>|<)")
_ASSIGN = re.compile(r"^([A-Za-z_]\w*)=(.*)$", re.S)
_KEYWORDS = {"if", "then", "else", "elif", "do", "while", "until", "!", "{", "time",
             "command", "exec", "nohup", "sudo", "builtin"}


def _mktemp(inner, env):
    """$(mktemp ...) が作る場所を返す。mktemp でないか、場所が分からなければ UNKNOWN。"""
    words = [_Lexer(w, env)._word() for w in inner.split()]
    if words[:1] != ["mktemp"]:
        return UNKNOWN
    places = [w for w in words[1:] if not w.startswith("-")]
    if not places:
        return "/tmp/mktemp"
    return places[0] + "/mktemp" if places[0].startswith("/") else UNKNOWN


@dataclass
class Command:
    """1 つの単純なコマンド。cwd は、そのコマンドが動く場所（分からなければ UNKNOWN を含む）。"""
    args: list
    cwd: str
    writes: list = field(default_factory=list)  # リダイレクトの書き込み先
    stdin: str = ""  # ヒアドキュメントの本文

    def path(self, arg: str) -> str:
        return os.path.normpath(os.path.join(self.cwd, os.path.expanduser(arg)))


class _Lexer:
    def __init__(self, text, env):
        self.s, self.i, self.env, self.subs = text, 0, env, []

    def _until_paren(self):
        """$( の直後から対応する ) までを返す。"""
        start, depth, quote = self.i, 1, ""
        while self.i < len(self.s):
            c = self.s[self.i]
            if c == "\\" and quote != "'":
                self.i += 1
            elif quote:
                quote = "" if c == quote else quote
            elif c in "'\"":
                quote = c
            elif c in "()":
                depth += 1 if c == "(" else -1
                if depth == 0:
                    self.i += 1
                    return self.s[start:self.i - 1]
            self.i += 1
        return self.s[start:]

    def _dollar(self):
        """$ から始まる展開を読み、値（分からなければ UNKNOWN）を返す。"""
        if self.s.startswith("$(", self.i):
            self.i += 2
            inner = self._until_paren()
            self.subs.append(inner)
            return _mktemp(inner, self.env)
        m = re.compile(r"\$(?:\{([A-Za-z_]\w*)\}|([A-Za-z_]\w*)|\{[^}]*\}|[\d?@*#$!-])").match(self.s, self.i)
        if not m:
            self.i += 1
            return "$"
        self.i = m.end()
        name = m.group(1) or m.group(2)
        return self.env.get(name, UNKNOWN) if name else UNKNOWN

    def _word(self):
        out = []
        while self.i < len(self.s):
            c = self.s[self.i]
            if c.isspace() or c in ";|&()<>":
                break
            if c == "\\":
                out.append(self.s[self.i + 1:self.i + 2].replace("\n", ""))
                self.i += 2
            elif c == "'":
                end = self.s.find("'", self.i + 1)
                end = len(self.s) if end < 0 else end
                out.append(self.s[self.i + 1:end])
                self.i = end + 1
            elif c == '"':
                self.i += 1
                while self.i < len(self.s) and self.s[self.i] != '"':
                    if self.s[self.i] == "\\" and self.s[self.i + 1:self.i + 2] in ('"', "\\", "$", "`", "\n"):
                        out.append(self.s[self.i + 1].replace("\n", ""))
                        self.i += 2
                    elif self.s[self.i] in "$`":
                        out.append(self._expansion())
                    else:
                        out.append(self.s[self.i])
                        self.i += 1
                self.i += 1
            elif c in "$`":
                out.append(self._expansion())
            else:
                out.append(c)
                self.i += 1
        return "".join(out)

    def _expansion(self):
        if self.s[self.i] == "$":
            return self._dollar()
        end = self.s.find("`", self.i + 1)
        end = len(self.s) if end < 0 else end
        self.subs.append(self.s[self.i + 1:end])
        self.i = end + 1
        return UNKNOWN

    def next(self):
        """(種類, 値) を 1 つ返す。種類は op / redirect / word / end。"""
        while self.i < len(self.s):
            if self.s[self.i] in " \t\r":
                self.i += 1
            elif self.s.startswith("\\\n", self.i):
                self.i += 2
            elif self.s[self.i] == "#":
                end = self.s.find("\n", self.i)
                self.i = len(self.s) if end < 0 else end
            else:
                break
        if self.i >= len(self.s):
            return "end", ""
        m = _REDIRECT.match(self.s, self.i)
        if m:
            self.i = m.end()
            return "redirect", m.group(1)
        for op in _OPS:
            if self.s.startswith(op, self.i):
                self.i += len(op)
                return "op", op
        start = self.i
        word = self._word()
        if self.i == start:
            self.i += 1
        return "word", word

    def heredoc(self, delimiter, strip_tabs):
        lines = []
        while self.i < len(self.s):
            end = self.s.find("\n", self.i)
            end = len(self.s) if end < 0 else end
            line = self.s[self.i:end]
            self.i = end + 1
            if (line.lstrip("\t") if strip_tabs else line) == delimiter:
                break
            lines.append(line)
        return "\n".join(lines)


def parse(text, cwd, env=None, depth=0):
    """コマンド文字列を Command の並びにする。$(...) と bash -c の中身も含める。"""
    env = dict(os.environ if env is None else env)
    lexer, result = _Lexer(text, env), []
    cmd, heredocs, stack = Command([], cwd), [], []

    def finish():
        nonlocal cmd, cwd
        args = list(cmd.args)
        while args:
            m = _ASSIGN.match(args[0])
            if m:
                if len(args) == 1:
                    env[m.group(1)] = m.group(2)
                args.pop(0)
            elif args[0] in _KEYWORDS:
                args.pop(0)
            elif args[0] == "env" and len(args) > 1:
                args.pop(0)
            elif args[0] == "timeout" and len(args) > 2:
                args = args[2:]
            else:
                break
        cmd.args = args
        if args or cmd.writes:
            result.append(cmd)
        if args and args[0] == "cd":
            cwd = cmd.path(args[1] if len(args) > 1 else "~")
        if depth < 4 and args and args[0] in ("bash", "sh") and "-c" in args[1:-1]:
            result.extend(parse(args[args.index("-c") + 1], cwd, env, depth + 1))
        cmd = Command([], cwd)

    while True:
        kind, value = lexer.next()
        if lexer.subs:
            for sub in lexer.subs:
                if depth < 4:
                    result.extend(parse(sub, cwd, env, depth + 1))
            lexer.subs = []
        if kind == "word":
            cmd.args.append(value)
        elif kind == "redirect":
            _, target = lexer.next()
            if value in ("<<", "<<-"):
                heredocs.append((cmd, target, value == "<<-"))
            elif value in (">", ">>", ">|", "<>") or (value == ">&" and not re.fullmatch(r"\d+|-", target)):
                cmd.writes.append(target)
        else:
            finish()
            if value == "(":
                stack.append(cwd)
            elif value == ")" and stack:
                cwd = stack.pop()
                cmd.cwd = cwd
            if value == "\n":
                for owner, delimiter, strip_tabs in heredocs:
                    owner.stdin += lexer.heredoc(delimiter, strip_tabs)
                heredocs = []
        if kind == "end":
            return result


def git_call(cmd):
    """git のコマンドなら (サブコマンド, 引数, 作業ディレクトリ) を返す。違えば None。"""
    args = cmd.args
    if not args or os.path.basename(args[0]) != "git":
        return None
    i, cwd = 1, cmd.cwd
    while i < len(args) and args[i].startswith("-"):
        if args[i] == "-C" and i + 1 < len(args):
            cwd = os.path.normpath(os.path.join(cwd, os.path.expanduser(args[i + 1])))
        i += 2 if args[i] in ("-C", "-c", "--git-dir", "--work-tree") else 1
    return (args[i], args[i + 1:], cwd) if i < len(args) else None
