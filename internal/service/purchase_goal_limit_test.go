package service

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const goalLimitText = "The purchase goal must have at most 3 lines and 300 characters."

// goalLimitCase is one row of the TC-001 table; TC-002 uses the same literal table.
type goalLimitCase struct {
	name   string
	goal   string
	accept bool
}

func goalLimitCases() []goalLimitCase {
	return []goalLimitCase{
		{"300 ASCII characters", strings.Repeat("a", 300), true},
		{"300 accented letters", strings.Repeat("é", 300), true},
		{"300 emoji", strings.Repeat("😀", 300), true},
		{"3 lines", "a\nb\nc", true},
		{"3 lines and a trailing break", "a\nb\nc\n", true},
		{"300 characters with surrounding spaces and breaks", "     \n" + strings.Repeat("a", 300) + "     \n", true},
		{"300 characters on 2 lines", strings.Repeat("a", 150) + "\n" + strings.Repeat("a", 149), true},
		{"empty", "", true},
		{"whitespace only", "  \n ", true},
		{"3 lines with CRLF", "a\r\nb\r\nc", true},
		{"surrounding tabs", "\t" + strings.Repeat("a", 300) + "\t", true},
		{"301 ASCII characters", strings.Repeat("a", 301), false},
		{"301 emoji", strings.Repeat("😀", 301), false},
		{"4 lines", "a\nb\nc\nd", false},
		{"4 lines with an empty line", "a\n\nb\nc", false},
		{"301 characters on 3 lines", strings.Repeat("a", 100) + "\n" + strings.Repeat("a", 100) + "\n" + strings.Repeat("a", 99), false},
		{"4 lines with CRLF", "a\r\nb\r\nc\r\nd", false},
		{"4 lines with CR", "a\rb\rc\rd", false},
		{"297 letters and 2 CRLF on 3 lines", strings.Repeat("a", 99) + "\r\n" + strings.Repeat("a", 99) + "\r\n" + strings.Repeat("a", 99), false},
	}
}

// TC-001: the goal limit of 3 lines and 300 characters, counted after trimming.
func TestValidateGoal_TC001_LimitOf3LinesAnd300Characters(t *testing.T) {
	for _, tc := range goalLimitCases() {
		t.Run(tc.name, func(t *testing.T) {
			err := validateGoal(tc.goal)
			if tc.accept {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			var refusal *Error
			if !errors.As(err, &refusal) || refusal.Status != 400 || refusal.Code != "INVALID_PURCHASE_GOAL" || refusal.Message != goalLimitText {
				t.Fatalf("error %#v, want 400 INVALID_PURCHASE_GOAL %q", err, goalLimitText)
			}
		})
	}
}

// longStoredGoal is a 500-character goal on 5 lines, saved before the limit.
var longStoredGoal = strings.Repeat(strings.Repeat("g", 100)+"\n", 4) + strings.Repeat("g", 96)

// TC-007: a stored over-limit goal is sent in full in a requested AI review.
func TestPurchaseGoalLimit_TC007_StoredLongGoalSentInFullToReview(t *testing.T) {
	service, database, reviewer, _ := newReviewService(t, true)
	insertGoal(t, database, "L", "leboncoin", longStoredGoal, 0)
	if _, running, err := service.RequestAIReview(context.Background(), "L"); err != nil || running {
		t.Fatalf("request review: %v %v", running, err)
	}
	waitReviews(t, service, "L", false)
	if reviewer.calls() != 1 || reviewer.inputs[0].PurchaseGoal != longStoredGoal {
		t.Fatalf("review inputs %+v", reviewer.inputs)
	}
}

// TC-008: re-saving a stored over-limit goal changes nothing; a different long goal is refused.
func TestSetPurchaseGoal_TC008_StoredLongGoalKeptAndOtherLongGoalRefused(t *testing.T) {
	service, database, reviewer, _ := newReviewService(t, true)
	insertGoal(t, database, "L", "leboncoin", longStoredGoal, 0)
	ctx := context.Background()
	goal, changed, started, err := service.SetPurchaseGoal(ctx, "L", " "+longStoredGoal+"\n")
	if err != nil || goal != longStoredGoal || changed || started {
		t.Fatalf("same long goal: %v %v %v", changed, started, err)
	}
	_, _, _, err = service.SetPurchaseGoal(ctx, "L", longStoredGoal+"x")
	var refusal *Error
	if !errors.As(err, &refusal) || refusal.Code != "INVALID_PURCHASE_GOAL" {
		t.Fatalf("different long goal: %v", err)
	}
	if stored := itemGoal(t, service, ctx, "L"); stored != longStoredGoal || reviewer.calls() != 0 {
		t.Fatalf("stored goal %q, %d reviews", stored, reviewer.calls())
	}
}

// TC-019: existing goals are listed in the documented order (base letters, case, exact text).
func TestPurchaseGoals_TC019_DocumentedOrderWithAccentsAndLigature(t *testing.T) {
	service, database := newSessionService(t)
	for i, goal := range []string{"zoom", "écran", "dessin", "ecran", "Œuvre", "ordinateur"} {
		insertGoal(t, database, "order"+string(rune('a'+i)), "leboncoin", goal, 0)
	}
	assertGoals(t, service, context.Background(), "dessin", "ecran", "écran", "Œuvre", "ordinateur", "zoom")
}
