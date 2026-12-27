# Follow-ups of #409

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-03 Replace `t.Error(fmt.Sprintf(...))` with `t.Errorf(...)` in internal/amazon/browser_profil

Replace `t.Error(fmt.Sprintf(...))` with `t.Errorf(...)` in internal/amazon/browser_profile_test.go:514.

## R1-04 Make holdAfterOutputSignal in internal/amazon/browser_profile_test.go:418 return a result

Make holdAfterOutputSignal in internal/amazon/browser_profile_test.go:418 return a result struct instead of writing through bool out-pointers.
