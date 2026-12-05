---
name: allowed
description: uses every key of the claude-code profile
license: MIT
compatibility: any
metadata:
  deps.requires: "unknown"
allowed-tools: Read Grep
when_to_use: when testing W003
argument-hint: "[issue]"
arguments: issue
disable-model-invocation: false
user-invocable: true
disallowed-tools: Write
model: inherit
effort: low
context: fork
agent: Explore
background: true
hooks: {}
paths: "*.go"
shell: bash
---
# allowed
