"""PreToolUse hook の入出力。"""
import json
import sys


def read():
    try:
        return json.load(sys.stdin)
    except ValueError:
        return {}


def deny(reason):
    """ツールの実行を止め、理由と直し方を Claude に返して終了する。"""
    print(json.dumps({
        "hookSpecificOutput": {
            "hookEventName": "PreToolUse",
            "permissionDecision": "deny",
            "permissionDecisionReason": reason,
        }
    }, ensure_ascii=False))
    sys.exit(0)
