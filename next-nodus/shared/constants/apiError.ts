// Stable `error.code` values of the Go API that the screens react to.
export const API_ERROR_CODE = {
  versionConflict: "version_conflict",
  docNotFound: "doc_not_found",
  invalidParams: "invalid_params",
  // An emailed link that is unknown, expired or already used.
  invalidToken: "invalid_token",
  emailNotVerified: "email_not_verified",
  alreadyVerified: "already_verified",
} as const;
