#!/bin/sh
# Require a successful result from each of the six Verify dependencies.
set -eu
test "$#" -eq 6
for result do
    if [ "$result" != success ]; then
        echo "Required Verify dependency did not succeed: $result" >&2
        exit 1
    fi
done
