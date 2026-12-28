type FieldIssue = { path: PropertyKey[]; message: string };

export const toFieldErrors = (issues: FieldIssue[]): Record<string, string> =>
  Object.fromEntries(issues.map((issue) => [String(issue.path[0]), issue.message]));
