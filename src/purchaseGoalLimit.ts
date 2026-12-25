// Purchase goal limit (issue #412): at most 3 lines and 300 characters, as the server checks it.
export const goalLimitMessage = "The purchase goal must have at most 3 lines and 300 characters.";
export const goalLimitHint = "At most 3 lines and 300 characters.";

const maxGoalLines = 3;
const maxGoalChars = 300;

// The Unicode white space that Go's strings.TrimSpace removes.
const space = "[\\t\\n\\v\\f\\r \\u0085\\u00a0\\u1680\\u2000-\\u200a\\u2028\\u2029\\u202f\\u205f\\u3000]";
const surroundingSpace = new RegExp(`^${space}+|${space}+$`, "g");

// isGoalWithinLimit counts code points and lines of the trimmed goal; an empty goal is accepted.
export function isGoalWithinLimit(text: string): boolean {
  const goal = text.replace(surroundingSpace, "");
  if (goal === "") return true;
  return [...goal].length <= maxGoalChars && goal.split(/\r\n|\r|\n/).length <= maxGoalLines;
}
