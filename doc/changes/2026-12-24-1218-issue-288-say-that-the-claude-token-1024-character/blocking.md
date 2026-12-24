# Blocking review findings (round 1)

## R1-01 [spec] `doc/specifications/settings-secret-masking/functional.md:38`

Issue #288 asks that the documents make clear that the Claude 1024-character limit applies to the trimmed value. FR-SECRET-015 (added here) says so: "surrounding whitespace ... never makes the token too long". But the FR-SECRET-014 row, which this diff edits, still ends its Behaviour cell with "A non-empty input longer than the maximum is still rejected as before." Read literally, that keeps the ambiguity the issue reports: "<2000 spaces>" + a 100-character token is a non-empty input longer than 1024 characters, and it is accepted (TC-001). UC-SECRET-007 line 31 has the same problem ("an input longer than the maximum that contains any other character is still refused as before ... FR-CLT-SET-004"). Suggested fix: change the sentence to "A LeBoncoin input that is not whitespace only and is longer than 8192 characters, or a Claude token longer than 1024 characters after trimming, is still rejected as before (FR-SECRET-015)." Make the same change to UC-SECRET-007's "Too long and not whitespace only" alternative.

Triage: functional.md:38 FR-SECRET-014 still says a non-empty input longer than the maximum is rejected, which contradicts FR-SECRET-015 and TC-001 for a padded Claude token; the issue's whole purpose is removing this ambiguity. UC-SECRET-007:31 has the same wording but use cases are outside the code stages' paths.

