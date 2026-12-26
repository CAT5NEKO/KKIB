import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { IconBookmark, IconCategory, IconShieldLock, IconUsers } from "@tabler/icons-react";
import {
  fetchMe,
  listSessions,
  logout,
  revokeAllSessions,
  revokeOtherSessions,
  revokeSession,
} from "../../entities/session/api";
import { ApiError } from "../../shared/api/client";
import { AdminManager } from "../../features/admin-manage/container/AdminManager";
import { CategoryManager } from "../../features/category-manage/container/CategoryManager";
import { PresetManager } from "../../features/preset-manage/container/PresetManager";
import { StepUpDialog } from "../../features/auth-step-up/StepUpDialog";
import styles from "./Pages.module.css";

type SettingsTab = "categories" | "presets" | "security" | "admin";

export function SettingsPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [tab, setTab] = useState<SettingsTab>("categories");
  const [pendingAction, setPendingAction] = useState<(() => Promise<void>) | null>(null);
  const [error, setError] = useState("");
  const meQuery = useQuery({ queryKey: ["me"], queryFn: fetchMe });
  const isAdmin = meQuery.data?.user.role === "admin";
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
      <div className={styles.tabs} role="tablist" aria-label="設定の分類">
        <button
          type="button"
          role="tab"
          aria-selected={tab === "categories"}
          className={tab === "categories" ? styles.tabActive : styles.tab}
          onClick={() => setTab("categories")}
        >
          <IconCategory size={18} aria-hidden="true" />
          カテゴリ
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === "presets"}
          className={tab === "presets" ? styles.tabActive : styles.tab}
          onClick={() => setTab("presets")}
        >
          <IconBookmark size={18} aria-hidden="true" />
          タイトルプリセット
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === "security"}
          className={tab === "security" ? styles.tabActive : styles.tab}
          onClick={() => setTab("security")}
        >
          <IconShieldLock size={18} aria-hidden="true" />
          セキュリティ
        </button>
        {isAdmin ? (
          <button
            type="button"
            role="tab"
            aria-selected={tab === "admin"}
            className={tab === "admin" ? styles.tabActive : styles.tab}
            onClick={() => setTab("admin")}
          >
            <IconUsers size={18} aria-hidden="true" />
            管理
          </button>
        ) : null}
      </div>
      {tab === "categories" ? (
        <div className={styles.panel}>
          <CategoryManager />
        </div>
      ) : null}
      {tab === "presets" ? (
        <div className={styles.panel}>
          <PresetManager />
        </div>
      ) : null}
      {tab === "admin" && isAdmin && meQuery.data ? (
        <div className={styles.panel}>
          <AdminManager currentUserId={meQuery.data.user.id} runSensitive={runSensitive} />
        </div>
      ) : null}
      {tab === "security" ? (
        <div className={styles.page}>
          <div className={styles.panel}>
            <h2 className={styles.subheading}>ログイン中のセッション</h2>
            {error ? <p className={styles.error}>{error}</p> : null}
            {sessionsQuery.isError ? (
              <p className={styles.error}>セッションの読み込みに失敗しました。</p>
            ) : null}
            {sessionsQuery.isPending ? <p className={styles.muted}>読み込み中</p> : null}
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
          <button
            type="button"
            className={styles.secondaryButton}
            onClick={() => void handleLogout()}
          >
            ログアウト
          </button>
        </div>
      ) : null}
      {pendingAction ? (
        <StepUpDialog
          onCancel={() => setPendingAction(null)}
          onSuccess={() => void handleStepUpSuccess()}
        />
      ) : null}
    </section>
  );
}
