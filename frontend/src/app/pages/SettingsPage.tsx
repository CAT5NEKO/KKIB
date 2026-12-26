import styles from "./Pages.module.css";

export function SettingsPage() {
  return (
    <section className={styles.page}>
      <h1 className={styles.heading}>設定</h1>
      <div className={styles.panel}>
        <p className={styles.placeholder}>カテゴリやプリセットを管理します</p>
      </div>
    </section>
  );
}
