import { apiFetch } from "../../shared/api/client";

export type AdminUser = {
  id: string;
  email: string;
  role: "admin" | "user";
  status: "active" | "disabled";
  created_at: string;
  last_login_at: string | null;
};

export type AdminInvite = {
  id: string;
  email: string | null;
  role: "admin" | "user";
  expires_at: string;
  used_at: string | null;
  revoked_at: string | null;
  created_at: string;
};

export type AdminAuditLog = {
  id: number;
  actor_user_id: string;
  action: string;
  target_type: string;
  target_id: string;
  created_at: string;
};

export async function listAdminUsers(): Promise<AdminUser[]> {
  const response = await apiFetch<{ items: AdminUser[] }>("/api/admin/users");
  return response.items;
}

export async function updateAdminUser(
  userId: string,
  input: { role?: "admin" | "user"; status?: "active" | "disabled" },
): Promise<AdminUser> {
  const response = await apiFetch<{ user: AdminUser }>(
    `/api/admin/users/${encodeURIComponent(userId)}`,
    {
      method: "PATCH",
      body: input,
    },
  );
  return response.user;
}

export async function listAdminInvites(): Promise<AdminInvite[]> {
  const response = await apiFetch<{ items: AdminInvite[] }>("/api/admin/invites");
  return response.items;
}

export async function createAdminInvite(input: {
  email?: string | null;
  role?: "admin" | "user";
  days?: number;
}): Promise<{ invite: AdminInvite; code: string }> {
  return apiFetch("/api/admin/invites", {
    method: "POST",
    body: input,
  });
}

export async function revokeAdminInvite(inviteId: string): Promise<void> {
  await apiFetch(`/api/admin/invites/${encodeURIComponent(inviteId)}`, { method: "DELETE" });
}

export async function listAdminAuditLogs(): Promise<AdminAuditLog[]> {
  const response = await apiFetch<{ items: AdminAuditLog[] }>("/api/admin/audit-logs");
  return response.items;
}
