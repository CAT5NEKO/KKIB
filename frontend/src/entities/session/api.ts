import { apiFetch } from "../../shared/api/client";
import { clearDeviceKey, getOrCreateDeviceKey } from "../../shared/api/deviceKey";
import type { ChallengeResponse, Session, User } from "../../shared/api/types";

export async function loginStart(email: string, password: string): Promise<ChallengeResponse> {
  const key = await getOrCreateDeviceKey();
  return apiFetch<ChallengeResponse>("/api/auth/login/start", {
    method: "POST",
    authenticated: false,
    body: { email, password, public_key_jwk: key.publicJwk },
  });
}

export async function loginVerify(
  challengeId: string,
  otp: string,
): Promise<{ user: User; session: Session }> {
  return apiFetch("/api/auth/login/verify", {
    method: "POST",
    authenticated: false,
    body: { challenge_id: challengeId, otp },
  });
}

export async function resendOTP(challengeId: string): Promise<ChallengeResponse> {
  return apiFetch<ChallengeResponse>("/api/auth/resend", {
    method: "POST",
    authenticated: false,
    body: { challenge_id: challengeId },
  });
}

export async function fetchMe(): Promise<{ user: User; session: Session }> {
  return apiFetch("/api/auth/me");
}

export async function logout(): Promise<void> {
  await apiFetch<void>("/api/auth/logout", { method: "POST" });
  await clearDeviceKey();
}

export async function signupStart(
  inviteCode: string,
  email: string,
  password: string,
): Promise<ChallengeResponse> {
  return apiFetch<ChallengeResponse>("/api/auth/signup/start", {
    method: "POST",
    authenticated: false,
    body: { invite_code: inviteCode, email, password },
  });
}

export async function signupVerify(
  challengeId: string,
  otp: string,
): Promise<{ user: User; recovery_codes: string[] }> {
  return apiFetch("/api/auth/signup/verify", {
    method: "POST",
    authenticated: false,
    body: { challenge_id: challengeId, otp },
  });
}

export async function passwordResetStart(email: string): Promise<ChallengeResponse> {
  return apiFetch<ChallengeResponse>("/api/auth/password/reset/start", {
    method: "POST",
    authenticated: false,
    body: { email },
  });
}

export async function passwordResetComplete(
  challengeId: string,
  otp: string,
  recoveryCode: string,
  newPassword: string,
): Promise<void> {
  await apiFetch("/api/auth/password/reset/complete", {
    method: "POST",
    authenticated: false,
    body: {
      challenge_id: challengeId,
      otp,
      recovery_code: recoveryCode,
      new_password: newPassword,
    },
  });
}

export type SessionInfo = {
  id: string;
  current: boolean;
  user_agent: string;
  created_at: string;
  last_seen_at: string;
  expires_at: string;
};

export async function listSessions(): Promise<SessionInfo[]> {
  const response = await apiFetch<{ items: SessionInfo[] }>("/api/auth/sessions");
  return response.items;
}

export async function stepUpStart(password: string): Promise<ChallengeResponse> {
  return apiFetch<ChallengeResponse>("/api/auth/step-up/start", {
    method: "POST",
    body: { password },
  });
}

export async function stepUpVerify(
  challengeId: string,
  otp: string,
): Promise<{ elevated_until: string }> {
  return apiFetch("/api/auth/step-up/verify", {
    method: "POST",
    body: { challenge_id: challengeId, otp },
  });
}

export async function revokeSession(sessionId: string): Promise<void> {
  await apiFetch(`/api/auth/sessions/${encodeURIComponent(sessionId)}`, { method: "DELETE" });
}

export async function revokeOtherSessions(): Promise<void> {
  await apiFetch("/api/auth/sessions/revoke-others", { method: "POST" });
}

export async function revokeAllSessions(): Promise<void> {
  await apiFetch("/api/auth/sessions/revoke-all", { method: "POST" });
}
