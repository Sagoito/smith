# Run state

Run.Workspace remains the submission root. Run.Candidate holds the optional
absolute worktree path based on Run.BaseCommit. Run.Models.Review is selected
at intake. Attempts include the review stage. Run.Review stores the verdict,
reason and candidate fingerprint. The saved verdict is valid only for those
contents. Earlier failed checks remain in the report.

Assessment may pause or decline before allocating a candidate. Implementation
may retry after a check defect. Successful verification or a human review
block leads to an independent review. Only fully proven, approved, unchanged
candidates complete. No terminal run resumes.

Run.InstructionVersion identifies the embedded prompts across all stages.
A missing or mismatched fingerprint prevents resume and leaves the saved
report available for inspection or resume with its original runner.
