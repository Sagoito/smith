# Data model

- **Contract** has `version`, optional ordered `setup`, mandatory nonempty
  `baseline` and `verify` lists and optional `knowledge`.
- **Command** is an ordered list of literal strings. The first is a program
  name. Its position within a stage identifies the check.
- **Skill** has a name and a nonempty role list. **Tool** has server and
  tool names, a nonempty list of resources and a nonempty role list.
- **Run** pins the repository, base commit and configuration blob. It
  retains the host grant and remaining budget outside candidate storage.
- **Result** records the stage, command position, checked revision or
  fingerprint and exit outcome. A successful result applies only to
  the input that produced it.
