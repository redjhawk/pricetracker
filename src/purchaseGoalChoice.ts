import { useCallback, useEffect, useRef, useState } from "react";
import { listPurchaseGoals } from "./api/items";
import { isGoalWithinLimit } from "./purchaseGoalLimit";

export type GoalOption = { kind: "none" } | { kind: "existing"; goal: string } | { kind: "new" };
export interface GoalChoice { option: GoalOption; text: string }
export type GoalsState = { status: "loading" } | { status: "ready"; goals: string[] } | { status: "failed" };

export const noGoalChoice: GoalChoice = { option: { kind: "none" }, text: "" };

// goalLabel shows a goal by its first four words, on one line.
export function goalLabel(goal: string): string {
  const words = goal.trim().split(/\s+/);
  return words.length > 4 ? `${words.slice(0, 4).join(" ")}…` : words.join(" ");
}

// choiceFor selects a stored goal: "No goal" when empty, otherwise the goal itself.
export function choiceFor(goal: string): GoalChoice {
  return goal === "" ? noGoalChoice : { option: { kind: "existing", goal }, text: goal };
}

// isChoiceMode reports whether the drop-down is offered: goals loaded and at least one exists.
export function isChoiceMode(goals: GoalsState): goals is { status: "ready"; goals: string[] } {
  return goals.status === "ready" && goals.goals.length > 0;
}

// goalToSave is the goal text sent for the choice; the server trims it.
export function goalToSave(goals: GoalsState, choice: GoalChoice): string {
  if (goals.status === "loading") return "";
  if (isChoiceMode(goals) && choice.option.kind === "none") return "";
  return choice.text;
}

// goalOverLimit reports whether the goal that would be sent is above the goal limit.
export function goalOverLimit(goals: GoalsState, choice: GoalChoice): boolean {
  return !isGoalWithinLimit(goalToSave(goals, choice));
}

// Case and accents ignored, "œ" read as "oe". The client holds no copy of the server
// comparator (FR-GOAL-CHOICE-020, issue #332 merged into #412).
const baseCollator = new Intl.Collator("en", { sensitivity: "base" });

function comesAfter(goal: string, other: string): boolean {
  return (baseCollator.compare(other, goal) || (other < goal ? -1 : other > goal ? 1 : 0)) > 0;
}

// withGoal adds the item's own goal to the list when it is missing (stale list), just
// before the first server goal that comes after it; the server order is kept.
export function withGoal(goals: string[], goal: string): string[] {
  if (goal === "" || goals.includes(goal)) return goals;
  const index = goals.findIndex((other) => comesAfter(goal, other));
  return index < 0 ? [...goals, goal] : [...goals.slice(0, index), goal, ...goals.slice(index)];
}

// usePurchaseGoals loads the existing goals each time active becomes true.
export function usePurchaseGoals(active: boolean): { state: GoalsState; reload: () => void } {
  const [state, setState] = useState<GoalsState>({ status: "loading" });
  const latest = useRef(0);

  // load is the single loading path (FR-GOAL-CHOICE-024, issue #328 merged into #412); it
  // ignores answers after a newer request or after active became false.
  const load = useCallback((setFailedOnError: boolean) => {
    const request = ++latest.current;
    const current = () => latest.current === request;
    listPurchaseGoals().then(
      (goals) => { if (current()) setState({ status: "ready", goals }); },
      () => { if (setFailedOnError && current()) setState({ status: "failed" }); },
    );
  }, []);

  useEffect(() => {
    if (!active) return;
    setState({ status: "loading" });
    load(true);
    return () => { latest.current++; };
  }, [active, load]);

  // A failed reload keeps the current state.
  const reload = useCallback(() => load(false), [load]);

  return { state, reload };
}
