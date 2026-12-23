# Validation

Run make test and make verify. Build an inspected candidate outside its
checkout. Run python3 -I testdata/smith/show_active_ms.py /absolute/binary
or python3 -I testdata/smith/doctor_missing_path.py /absolute/binary in a
disposable environment. Expect 10 for the original missing behavior and 0
for an independently corrected executable. Check the original display trials
and all 16 tool subsets. Confirm repair and fallback in the offline CLI suite.
