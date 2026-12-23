# Evidence

The [eight Go controls](../010-test-additions/research.md#execution-controls)
show why exit codes alone are insufficient. Compare package and test
events, including child skips, and separate build failures from test
failures. A panic or missing tool can also fail a named test. Retain the
behavior probe as the independent source of criterion evidence.

The [manual replay](../009-criterion-evidence/results.md) covered the root
package. Run the entire original module suite to detect cross-package loss.
