import { request } from "./client";

export interface SessionUser {
  username: string;
  role: "admin" | "user";
  // Issue #277: true while the account must replace its temporary password.
  mustChangePassword?: boolean;
}

export interface SessionState {
  mode: "open" | "protected";
  user: SessionUser | null;
  version: string;
}

export interface UserSummary {
  username: string;
  lastLoginAt: string | null;
  mustChangePassword?: boolean;
}

// The answer of adding a user or resetting a password; the temporary password is shown once.
export interface TemporaryPasswordResult {
  user: UserSummary;
  temporaryPassword: string;
}

export function getSession(): Promise<SessionState> {
  return request<SessionState>("/api/v1/auth/session");
}

export async function login(username: string, password: string): Promise<SessionUser> {
  const response = await request<{ user: SessionUser }>("/api/v1/auth/login", {
    method: "POST",
    body: JSON.stringify({ username, password }),
  });
  return response.user;
}

export function logout(): Promise<void> {
  return request<void>("/api/v1/auth/logout", { method: "POST" });
}

export function logoutEverywhere(): Promise<void> {
  return request<void>("/api/v1/auth/logout-all", { method: "POST" });
}

export function changePassword(currentPassword: string, newPassword: string, newPasswordConfirmation: string): Promise<void> {
  return request<void>("/api/v1/auth/password", {
    method: "POST",
    body: JSON.stringify({ currentPassword, newPassword, newPasswordConfirmation }),
  });
}

export async function listUsers(): Promise<UserSummary[]> {
  const response = await request<{ users: UserSummary[] }>("/api/v1/admin/users");
  return response.users;
}

export function createUser(username: string): Promise<TemporaryPasswordResult> {
  return request<TemporaryPasswordResult>("/api/v1/admin/users", {
    method: "POST",
    body: JSON.stringify({ username }),
  });
}

function userPath(username: string) {
  return `/api/v1/admin/users/${encodeURIComponent(username)}`;
}

export function resetUserPassword(username: string): Promise<TemporaryPasswordResult> {
  return request<TemporaryPasswordResult>(`${userPath(username)}/reset-password`, { method: "POST" });
}

export function endUserSessions(username: string): Promise<void> {
  return request<void>(`${userPath(username)}/end-sessions`, { method: "POST" });
}

export function removeUser(username: string): Promise<void> {
  return request<void>(userPath(username), { method: "DELETE" });
}
