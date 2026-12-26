import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { listCategories } from "../../entities/category/api";
import { logout } from "../../entities/session/api";
import styles from "./Pages.module.css";

export function SettingsPage() {
  const navigate = useNavigate();
  const categoriesQuery = useQuery({ queryKey: ["categories"], queryFn: listCategories });

  async function handleLogout() {
    await logout();
    await navigate({ to: "/login" });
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
      <button type="button" className={styles.secondaryButton} onClick={handleLogout}>
        ログアウト
      </button>
    </section>
  );
}
