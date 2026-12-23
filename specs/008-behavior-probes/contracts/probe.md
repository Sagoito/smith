# Supplemental probe contract

Place a standalone Python 3 script under testdata/smith. Its basename names
the expected behavior. The assessor returns one exact offered filename in
verification or an empty string. Only an actionable result can select a
probe. The host builds the root CLI and runs the trusted script in isolated
Python mode with one absolute binary path, inside the verification sandbox.

Exit 0 for success or 10 for a demonstrated mismatch with a concise stdout
diagnostic. Other exits, launch errors and empty mismatches stop execution.
Use temporary inputs, a controlled child environment and timeouts. Avoid
network, real accounts and private data. A probe that already passes the
base cannot establish a change. Missing coverage still blocks readiness.
