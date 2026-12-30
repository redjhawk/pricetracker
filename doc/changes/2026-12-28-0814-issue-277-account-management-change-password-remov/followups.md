# Follow-ups of #277

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-01 Move `submittingRef.current = false; setSubmitting(false);` into a `finally` block in `src

Move `submittingRef.current = false; setSubmitting(false);` into a `finally` block in `src/changePassword.ts:50-56`.

## R1-02 Narrow `cause` once and use `cause.message` directly in `src/changePassword.ts:57-58`.

Narrow `cause` once and use `cause.message` directly in `src/changePassword.ts:57-58`.

## R1-03 Check whether callers of `useChangePassword` need `submittingRef` (`src/changePassword.ts:

Check whether callers of `useChangePassword` need `submittingRef` (`src/changePassword.ts:63`); expose only `submitting` if not.

## R1-04 Put the minimum length in a named constant for the helper text in `src/components/ChangePa

Put the minimum length in a named constant for the helper text in `src/components/ChangePasswordFields.tsx:14`.

## R1-05 Consider a small request struct for `Service.ChangePassword` in `internal/service/account.

Consider a small request struct for `Service.ChangePassword` in `internal/service/account.go:46`.

## R1-06 Use `user.Username` for the LAST_USER message in `internal/service/account.go:174`, for re

Use `user.Username` for the LAST_USER message in `internal/service/account.go:174`, for readability.
