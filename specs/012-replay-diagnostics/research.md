# Evidence

The [011 experiments](../011-test-execution/results.md) only measured
total active time. A live run on 337fbde demonstrated that an assertion
can share the private diagnostic with JSON framing and a launcher warning.
The assertion was still readable in Doctor. Longer messages risk losing
the cause because the host retains the tail. Test that failure directly.

The [Go controls](../010-test-additions/research.md) show that named
failure alone cannot distinguish setup errors from regressions.
