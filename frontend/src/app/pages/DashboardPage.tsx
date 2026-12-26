import { useState } from "react";
import styles from "./Pages.module.css";

function formatDate(date: Date) {
  return new Intl.DateTimeFormat("ja-JP", {
    year: "numeric",
    month: "long",
    day: "numeric",
    weekday: "short",
  }).format(date);
}

function getTodayLabel() {
  return formatDate(new Date());
}

export function DashboardPage() {
  const [today] = useState(getTodayLabel);

  return (
    <section className={styles.page}>
      <p className={styles.date}>{today}</p>
      <button type="button" className={styles.primaryButton}>
        新規追加
      </button>
      <div className={styles.panel}>
        <h1 className={styles.heading}>今月の実質支出</h1>
        <p className={styles.placeholder}>まだ記録がありません</p>
      </div>
    </section>
  );
}
