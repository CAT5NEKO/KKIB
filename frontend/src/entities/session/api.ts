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
