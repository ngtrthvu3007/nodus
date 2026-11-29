// The part of a zod issue a form needs: which field, and what to show under it.
type FieldIssue = { path: PropertyKey[]; message: string };

// The issues of a failed safeParse as one message per field ({ email: "Enter a valid email." }), for a form's state.
export const toFieldErrors = (issues: FieldIssue[]): Record<string, string> =>
  Object.fromEntries(issues.map((issue) => [String(issue.path[0]), issue.message]));
