# Decisions from the M4 baseline

See [live replays and gaps](../../docs/evaluations/m5/README.md) and
[first-party engineering reports](../../docs/evaluations/m5/industry.md).
These are design decisions to validate, not measured M5 results.

| Question | Decision and rationale | Alternative considered |
| --- | --- | --- |
| Who defines success? | Before implementation the existing read-only assessor selects from trusted observations. The host checks structure, executes them and saves actual results. The reviewer checks meaning against the original text. | Author-written tests alone can share the defect. A second model alone cannot supply missing runtime evidence. |
| How do we handle natural language? | Associate criterion IDs with one or more bounded observation IDs. A statement can require several facts. Record any unmet clause. Keep the existing literal and help bindings. | Requiring users to supply test scripts or a companion file transfers engineering work to them. Encoding the two stories verbatim would reward memorization. |
| How much flexibility? | Pilot reusable table-driven command and parsing checks. Run only trusted adapters. Add new capabilities through separate reviewed changes when unsupported stories recur. | Unrestricted generated checks would let the candidate define the acceptance gate. An in-house test language adds complexity before demand is known. |
| Which test edits? | Accept independently validated additions. Require review if existing test behavior might be removed. Replay the original suite separately. | Automatically allowing any test diff misses disabled coverage. A blanket stop makes ordinary engineering tasks impossible to deliver unattended. |
| What if review rejects it? | Allow one correction for a specific reproducible defect, charged to the existing correction pool. Repeat all gates. Stop if evidence is missing, subjective or ambiguous. | Unlimited retries waste time. Sending every defect to a person prevents the agent from completing routine work. |

## Evaluation evidence

[SWE-bench grading](https://github.com/SWE-bench/SWE-bench/blob/main/swebench/harness/grading.py)
separates newly passing checks from previously working cases. Keep that distinction.
[OpenAI's audit](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/)
found incorrect tests and contamination in an investigated subset. Inspect our
checks for accidental implementation constraints and include equivalent valid
solutions. A public benchmark score cannot establish the reliability of our
clarification, publication or recovery behavior.

[Anthropic's evaluation guidance](https://www.anthropic.com/research/demystifying-evals-for-ai-agents)
distinguishes finding one success in multiple attempts from succeeding reliably.
Publish each run, including failed first attempts. Do not select only the best.
