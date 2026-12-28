// docs:write includes reading.
export type TokenScope = "docs:read" | "docs:write";

export interface AccessToken {
  id: string;
  name: string;
  scope: TokenScope;
  createdAt: string;
  lastUsedAt: string | null;
}

export interface CreateTokenRequest {
  name: string;
  scope: TokenScope;
  password: string;
}

export interface CreatedToken {
  id: string;
  name: string;
  scope: TokenScope;
  token: string;
}
