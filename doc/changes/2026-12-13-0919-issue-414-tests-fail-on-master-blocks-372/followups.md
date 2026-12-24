# Follow-ups of #414

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-01 Reuse `close()` (via a ref to the latest close) in the capture-phase Escape handler in `sr

Reuse `close()` (via a ref to the latest close) in the capture-phase Escape handler in `src/components/SettingsModal.tsx:118-127` so the saving guard lives in one place; consider `stopPropagation()` so onClose runs once per Escape.

## R1-02 Hold the latest close in a ref so the Escape listener in `src/components/SettingsModal.tsx

Hold the latest close in a ref so the Escape listener in `src/components/SettingsModal.tsx:127` depends only on `open`.

## R1-03 Split `loadingLoadedEscapeRound` in `tests/leboncoin-session-settings.spec.ts:~1257` into

Split `loadingLoadedEscapeRound` in `tests/leboncoin-session-settings.spec.ts:~1257` into small step helpers and reuse them in TC-001..TC-003.

## R1-04 In `tests/leboncoin-session-settings.spec.ts:1219` and TC-009, comment why the fixed `wait

In `tests/leboncoin-session-settings.spec.ts:1219` and TC-009, comment why the fixed `waitForTimeout` pauses are part of the scenario, or replace them with waits on observable state.

## R1-05 Replace the `aria-label|label|textContent` matching in `focusDialogControl` (`tests/lebonc

Replace the `aria-label|label|textContent` matching in `focusDialogControl` (`tests/leboncoin-session-settings.spec.ts:1227`) with role-based `toBeFocused()` assertions.
