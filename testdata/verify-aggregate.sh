#!/bin/sh
set -eu

sh scripts/verify-aggregate.sh success success success success success success
for bad in failure skipped cancelled ''; do
    for position in 1 2 3 4 5 6; do
        set --
        for index in 1 2 3 4 5 6; do
            if [ "$index" = "$position" ]; then
                set -- "$@" "$bad"
            else
                set -- "$@" success
            fi
        done
        if sh scripts/verify-aggregate.sh "$@" 2>/dev/null; then
            echo "Aggregate accepted '$bad' at position $position" >&2
            exit 1
        fi
    done
done
if sh scripts/verify-aggregate.sh success success success success success; then
    echo "Aggregate accepted a missing dependency" >&2
    exit 1
fi

workflow=.github/workflows/verify.yml
aggregate=$(sed -n '/^  verify:$/,/^  [a-z].*:$/p' "$workflow")
echo "$aggregate" | grep -Fxq '    needs: [quality, tests, security, build-linux, build-macos, acceptance]'
echo "$aggregate" | grep -Fxq '    if: ${{ always() }}'
echo "$aggregate" | grep -Fxq '      - run: sh scripts/verify-aggregate.sh "$QUALITY" "$TESTS" "$SECURITY" "$LINUX" "$MACOS" "$ACCEPTANCE"'
for pair in QUALITY:quality TESTS:tests SECURITY:security LINUX:build-linux MACOS:build-macos ACCEPTANCE:acceptance; do
    job=${pair#*:}
    grep -Fxq "      - run: make $job" "$workflow"
    echo "$aggregate" | grep -Fxq "          ${pair%:*}: \${{ needs.$job.result }}"
done
