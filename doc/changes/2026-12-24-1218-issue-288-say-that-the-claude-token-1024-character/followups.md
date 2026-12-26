# Follow-ups of #288

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-02 Remove the space in "whatever its length ," in `doc/specifications/settings-secret-masking

Remove the space in "whatever its length ," in `doc/specifications/settings-secret-masking/technical.md:259`.

## R1-03 Drop or scope `TestClaudeLimit_TC007_BothDocumentsKeepTheTrimmedLimitWording` in `internal

Drop or scope `TestClaudeLimit_TC007_BothDocumentsKeepTheTrimmedLimitWording` in `internal/service/claude_limit_docs_test.go:86`; TC005/TC006 already cover it.

## R1-04 Reduce the doc tests in `internal/service/claude_limit_docs_test.go` to key phrases rather

Reduce the doc tests in `internal/service/claude_limit_docs_test.go` to key phrases rather than full sentences.
