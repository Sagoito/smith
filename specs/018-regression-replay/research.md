# Replay boundaries

The worktree snapshot selects test files independently from other edits.
Reuse it for modified bodies. Restrict comparisons to one package and
preserve other declarations. An intentional expectation change can make
the old test fail on new production. Retain the original suite result.
Allow only the corresponding changed test and its ancestors to differ
when the same named failure reverses with the updated expectation.
Require independent interpretation of the named diagnostics.
