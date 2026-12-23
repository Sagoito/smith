# Data model

Probe.name is a basename of a regular Python file in testdata/smith at
the base commit, limited to 64 lowercase letters, digits, underscores or
hyphens before the extension. Probe.source is the Git blob selected once.
Check.attempt zero identifies base observations. Later attempts use the
candidate fingerprint and ordinal. Check.exit distinguishes observed
mismatch from setup failure by the [protocol](contracts/probe.md).
