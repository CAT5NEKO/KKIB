import type { FormEvent } from "react";
import type { AdminAuditLog, AdminInvite, AdminUser } from "../../../entities/admin/api";
import styles from "./AdminManager.module.css";

type Props = {
  currentUserId: string;
  now: number;
  users: AdminUser[];
  invites: AdminInvite[];
  auditLogs: AdminAuditLog[];
  loading: boolean;
  loadError: boolean;
  error: string;
  pending: boolean;
  inviteEmail: string;
  inviteDays: string;
  inviteRole: "user" | "admin";
  generatedCode: string;
  onInviteEmailChange: (value: string) => void;
  onInviteDaysChange: (value: string) => void;
  onInviteRoleChange: (value: "user" | "admin") => void;
  onCreateInvite: (event: FormEvent) => void;
  onToggleStatus: (user: AdminUser) => void;
  onToggleRole: (user: AdminUser) => void;
  onRevokeInvite: (inviteId: string) => void;
};

function inviteState(invite: AdminInvite, now: number) {
  if (invite.used_at) {
    return "使用済み";
  }
  if (invite.revoked_at) {
    return "失効";
  }
  if (new Date(invite.expires_at).getTime() <= now) {
    return "期限切れ";
  }
  return "有効";
}

function formatDateTime(value: string) {
  return value.replace("T", " ").slice(0, 16);
}

export function AdminManagerPresenter(props: Props) {
  return (
    <div className={styles.wrapper}>
      {props.error ? <p className={styles.error}>{props.error}</p> : null}
      {props.loadError ? (
        <p className={styles.error}>管理データの読み込みに失敗しました。</p>
      ) : null}
      {props.loading ? <p className={styles.lead}>読み込み中</p> : null}
      <section className={styles.section}>
        <h2 className={styles.sectionTitle}>ユーザー一覧</h2>
        <ul className={styles.userList}>
          {props.users.map((user) => {
            const isSelf = user.id === props.currentUserId;
            return (
              <li key={user.id} className={styles.userRow}>
                <div className={styles.userPrimary}>
                  <span className={styles.userEmail}>{user.email}</span>
                  <span className={styles.badges}>
                    {isSelf ? <span className={styles.badge}>自分</span> : null}
                    <span className={styles.badge}>
                      {user.role === "admin" ? "管理者" : "一般"}
                    </span>
                    <span className={styles.badge}>
                      {user.status === "active" ? "有効" : "停止中"}
                    </span>
                  </span>
                </div>
                <span className={styles.muted}>作成: {formatDateTime(user.created_at)}</span>
                <span className={styles.userActions}>
                  <button
                    type="button"
                    className={styles.secondaryButton}
                    disabled={props.pending || isSelf}
                    onClick={() => props.onToggleStatus(user)}
                  >
                    {user.status === "active" ? "停止" : "再開"}
                  </button>
                  <button
                    type="button"
                    className={styles.secondaryButton}
                    disabled={props.pending || isSelf}
                    onClick={() => props.onToggleRole(user)}
                  >
                    {user.role === "admin" ? "一般にする" : "管理者にする"}
                  </button>
                </span>
              </li>
            );
          })}
        </ul>
      </section>
      <section className={styles.section}>
        <h2 className={styles.sectionTitle}>招待コード</h2>
        <form className={styles.inviteForm} onSubmit={props.onCreateInvite}>
          <input
            type="email"
            aria-label="招待メールアドレス（任意）"
            placeholder="メールアドレス（任意）"
            value={props.inviteEmail}
            onChange={(event) => props.onInviteEmailChange(event.target.value)}
          />
          <select
            aria-label="招待ロール"
            value={props.inviteRole}
            onChange={(event) => props.onInviteRoleChange(event.target.value as "user" | "admin")}
          >
            <option value="user">一般</option>
            <option value="admin">管理者</option>
          </select>
          <select
            aria-label="有効日数"
            value={props.inviteDays}
            onChange={(event) => props.onInviteDaysChange(event.target.value)}
          >
            <option value="7">7日有効</option>
            <option value="30">30日有効</option>
            <option value="90">90日有効</option>
          </select>
          <button type="submit" className={styles.primaryButton} disabled={props.pending}>
            招待コードを発行
          </button>
        </form>
        {props.generatedCode ? (
          <p className={styles.generated}>
            発行コード（一度だけ表示）: <code>{props.generatedCode}</code>
          </p>
        ) : null}
        <ul className={styles.inviteList}>
          {props.invites.map((invite) => {
            const state = inviteState(invite, props.now);
            return (
              <li key={invite.id} className={styles.inviteRow}>
                <div className={styles.invitePrimary}>
                  <span className={styles.inviteEmail}>{invite.email || "メール指定なし"}</span>
                  <span className={styles.badges}>
                    <span className={styles.badge}>
                      {invite.role === "admin" ? "管理者" : "一般"}
                    </span>
                    <span className={styles.badge}>{state}</span>
                  </span>
                </div>
                <span className={styles.muted}>期限: {formatDateTime(invite.expires_at)}</span>
                <div className={styles.rowAction}>
                  {state === "有効" ? (
                    <button
                      type="button"
                      className={styles.secondaryButton}
                      disabled={props.pending}
                      onClick={() => props.onRevokeInvite(invite.id)}
                    >
                      失効
                    </button>
                  ) : null}
                </div>
              </li>
            );
          })}
        </ul>
      </section>
      <section className={styles.section}>
        <h2 className={styles.sectionTitle}>監査ログ</h2>
        {props.auditLogs.length === 0 ? (
          <p className={styles.muted}>まだ監査ログがありません</p>
        ) : (
          <ul className={styles.auditList}>
            {props.auditLogs.slice(0, 20).map((log) => (
              <li key={log.id} className={styles.auditRow}>
                <span className={styles.auditTime}>{formatDateTime(log.created_at)}</span>
                <span className={styles.auditAction}>{log.action}</span>
                <span className={styles.auditTarget}>
                  {log.target_type}: {log.target_id.slice(0, 8)}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}
