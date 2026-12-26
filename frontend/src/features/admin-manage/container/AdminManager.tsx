import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createAdminInvite,
  listAdminAuditLogs,
  listAdminInvites,
  listAdminUsers,
  revokeAdminInvite,
  updateAdminUser,
  type AdminUser,
} from "../../../entities/admin/api";
import { ApiError } from "../../../shared/api/client";
import { AdminManagerPresenter } from "../presenter/AdminManagerPresenter";

type Props = {
  currentUserId: string;
  runSensitive: (action: () => Promise<void>) => Promise<void>;
};

function currentTimestamp() {
  return Date.now();
}

export function AdminManager({ currentUserId, runSensitive }: Props) {
  const queryClient = useQueryClient();
  const [now] = useState(currentTimestamp);
  const usersQuery = useQuery({ queryKey: ["admin", "users"], queryFn: listAdminUsers });
  const invitesQuery = useQuery({ queryKey: ["admin", "invites"], queryFn: listAdminInvites });
  const auditQuery = useQuery({ queryKey: ["admin", "audit"], queryFn: listAdminAuditLogs });
  const [error, setError] = useState("");
  const [inviteEmail, setInviteEmail] = useState("");
  const [inviteDays, setInviteDays] = useState("7");
  const [inviteRole, setInviteRole] = useState<"user" | "admin">("user");
  const [generatedCode, setGeneratedCode] = useState("");

  async function refreshAdminData() {
    await queryClient.invalidateQueries({ queryKey: ["admin"] });
  }

  const updateMutation = useMutation({
    mutationFn: (input: {
      user: AdminUser;
      patch: { role?: "admin" | "user"; status?: "active" | "disabled" };
    }) => updateAdminUser(input.user.id, input.patch),
    onSuccess: async () => {
      setError("");
      await refreshAdminData();
    },
    onError: (caught) => {
      setError(caught instanceof ApiError ? caught.message : "更新に失敗しました");
    },
  });

  const createInviteMutation = useMutation({
    mutationFn: createAdminInvite,
    onSuccess: async (result) => {
      setError("");
      setGeneratedCode(result.code);
      setInviteEmail("");
      await refreshAdminData();
    },
    onError: (caught) => {
      setError(caught instanceof ApiError ? caught.message : "招待コードの発行に失敗しました");
    },
  });

  const revokeMutation = useMutation({
    mutationFn: revokeAdminInvite,
    onSuccess: async () => {
      setError("");
      await refreshAdminData();
    },
    onError: (caught) => {
      setError(caught instanceof ApiError ? caught.message : "失効に失敗しました");
    },
  });

  async function updateUserWithStepUp(
    user: AdminUser,
    patch: { role?: "admin" | "user"; status?: "active" | "disabled" },
  ) {
    await runSensitive(async () => {
      await updateMutation.mutateAsync({ user, patch });
    });
  }

  function handleToggleStatus(user: AdminUser) {
    if (user.status === "active" && !window.confirm(`${user.email}を停止しますか？`)) {
      return;
    }
    void updateUserWithStepUp(user, {
      status: user.status === "active" ? "disabled" : "active",
    });
  }

  function handleToggleRole(user: AdminUser) {
    void updateUserWithStepUp(user, {
      role: user.role === "admin" ? "user" : "admin",
    });
  }

  function handleCreateInvite(event: FormEvent) {
    event.preventDefault();
    const days = Number(inviteDays);
    if (!Number.isInteger(days) || days <= 0) {
      setError("有効日数は正の整数で入力してください");
      return;
    }
    void runSensitive(async () => {
      await createInviteMutation.mutateAsync({
        email: inviteEmail.trim() === "" ? null : inviteEmail.trim(),
        role: inviteRole,
        days,
      });
    });
  }

  function handleRevokeInvite(inviteId: string) {
    void runSensitive(async () => {
      await revokeMutation.mutateAsync(inviteId);
    });
  }

  return (
    <AdminManagerPresenter
      currentUserId={currentUserId}
      now={now}
      users={usersQuery.data ?? []}
      invites={invitesQuery.data ?? []}
      auditLogs={auditQuery.data ?? []}
      loading={usersQuery.isPending || invitesQuery.isPending || auditQuery.isPending}
      loadError={usersQuery.isError || invitesQuery.isError || auditQuery.isError}
      error={error}
      pending={
        updateMutation.isPending || createInviteMutation.isPending || revokeMutation.isPending
      }
      inviteEmail={inviteEmail}
      inviteDays={inviteDays}
      inviteRole={inviteRole}
      generatedCode={generatedCode}
      onInviteEmailChange={setInviteEmail}
      onInviteDaysChange={setInviteDays}
      onInviteRoleChange={setInviteRole}
      onCreateInvite={handleCreateInvite}
      onToggleStatus={handleToggleStatus}
      onToggleRole={handleToggleRole}
      onRevokeInvite={handleRevokeInvite}
    />
  );
}
