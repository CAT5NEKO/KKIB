import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { listCategories } from "../../entities/category/api";
import {
  listSessions,
  logout,
  revokeAllSessions,
  revokeOtherSessions,
  revokeSession,
} from "../../entities/session/api";
import { ApiError } from "../../shared/api/client";
import { StepUpDialog } from "../../features/auth-step-up/StepUpDialog";
import styles from "./Pages.module.css";

export function SettingsPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [pendingAction, setPendingAction] = useState<(() => Promise<void>) | null>(null);
  const [error, setError] = useState("");
  const categoriesQuery = useQuery({ queryKey: ["categories"], queryFn: listCategories });
  const sessionsQuery = useQuery({ queryKey: ["sessions"], queryFn: listSessions });

  async function runSensitive(action: () => Promise<void>) {
    setError("");
    try {
      await action();
      await queryClient.invalidateQueries({ queryKey: ["sessions"] });
    } catch (caught) {
      if (caught instanceof ApiError && caught.code === "step_up_required") {
        setPendingAction(() => action);
        return;
      }
      setError(caught instanceof ApiError ? caught.message : "操作に失敗しました");
    }
  }

  async function handleLogout() {
    await logout();
    await navigate({ to: "/login" });
  }

  async function handleStepUpSuccess() {
    const action = pendingAction;
    setPendingAction(null);
    if (action) {
      await runSensitive(action);
    }
  }

  return (
    <section className={styles.page}>
      <h1 className={styles.heading}>設定</h1>
      <div className={styles.panel}>
        <h2 className={styles.subheading}>カテゴリ</h2>
        <ul className={styles.list}>
          {(categoriesQuery.data ?? []).map((item) => (
            <li key={item.id} className={styles.listRow}>
              <span>{item.name}</span>
              {item.exclude_from_total ? <span className={styles.badge}>除外</span> : null}
            </li>
          ))}
        </ul>
      </div>
      <div className={styles.panel}>
        <h2 className={styles.subheading}>ログイン中のセッション</h2>
        {error ? <p className={styles.error}>{error}</p> : null}
        <ul className={styles.list}>
          {(sessionsQuery.data ?? []).map((session) => (
            <li key={session.id} className={styles.sessionRow}>
              <span>
                {session.user_agent || "不明な端末"}
                {session.current ? "（この端末）" : ""}
              </span>
              <span className={styles.muted}>最終利用: {session.last_seen_at}</span>
              {!session.current ? (
                <button
                  type="button"
                  className={styles.secondaryButton}
                  onClick={() => void runSensitive(() => revokeSession(session.id))}
                >
                  失効
                </button>
              ) : null}
            </li>
          ))}
        </ul>
        <div className={styles.actionsRow}>
          <button
            type="button"
            className={styles.secondaryButton}
            onClick={() => void runSensitive(revokeOtherSessions)}
          >
            他端末をログアウト
          </button>
          <button
            type="button"
            className={styles.secondaryButton}
            onClick={() => void runSensitive(revokeAllSessions)}
          >
            全端末をログアウト
          </button>
        </div>
      </div>
      <button type="button" className={styles.secondaryButton} onClick={() => void handleLogout()}>
        ログアウト
      </button>
      {pendingAction ? (
        <StepUpDialog
          onCancel={() => setPendingAction(null)}
          onSuccess={() => void handleStepUpSuccess()}
        />
      ) : null}
    </section>
  );
}
