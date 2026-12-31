# Private issue data

The run report records the issue URL, original title and body, normalized
story and brief. The brief holds paginated comments and references resolved
at the base commit. The shared reader limits the issue and comments to
256 KiB, the references to 32 and each text file to 64 KiB.

A clarification appends to the saved run. Resume parses the saved story
and uses the saved brief. File runs have no issue metadata. Daemon mode
continues to control its own clarification and draft behavior.
