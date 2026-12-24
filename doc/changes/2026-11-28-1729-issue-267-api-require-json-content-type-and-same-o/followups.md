# Follow-ups of #267

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-01 Move the #267 request-check e2e tests and their protected-mode API mock out of `tests/item

Move the #267 request-check e2e tests and their protected-mode API mock out of `tests/item-refresh.spec.ts` (around line 182) into their own spec, e.g. `tests/api-request-checks.spec.ts`.

## R1-02 Build `appOrigin` in `tests/item-refresh.spec.ts:183` from the Playwright baseURL instead

Build `appOrigin` in `tests/item-refresh.spec.ts:183` from the Playwright baseURL instead of hardcoding `http://127.0.0.1:4173`.

## R1-03 Make TC-014 in `tests/item-refresh.spec.ts:303` less brittle: assert content type and Orig

Make TC-014 in `tests/item-refresh.spec.ts:303` less brittle: assert content type and Origin for each state-changing request instead of checking the exact order of all requests.
