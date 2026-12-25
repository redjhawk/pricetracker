# Follow-ups of #269

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-02 Put the hash recipe (salt, key length, cost) in one shared helper used by both `newPasswor

Put the hash recipe (salt, key length, cost) in one shared helper used by both `newPasswordHash` and `HashPassword` in `internal/service/auth.go` (around line 175).

## R1-03 Consider a `passwordHash{iterations, salt, key}` struct returned by `parsePasswordHash` in

Consider a `passwordHash{iterations, salt, key}` struct returned by `parsePasswordHash` in `internal/service/auth.go:157`.

## R1-04 Make the `checkPassword` result explicit (named results or a small struct) in `internal/se

Make the `checkPassword` result explicit (named results or a small struct) in `internal/service/auth.go:216`.
