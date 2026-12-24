# Blocking review findings about the tests (round 1)

## R1-04 [standards] `internal/httpapi/http_server_docs_test.go:108`

The test reads doc/changes/*-issue-411-*/testcases.md, a transient change-folder artifact. It fails once the folder is archived or renamed. Remove this dependency.

Triage: TC-018 test (http_server_docs_test.go:108) globs doc/changes/*-issue-411-*/testcases.md, a transient change-folder record; readDoc fails fatally once the folder is archived or renamed, so the suite will break.

