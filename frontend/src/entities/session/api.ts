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
