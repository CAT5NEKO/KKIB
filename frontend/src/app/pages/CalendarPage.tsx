import styles from "./Pages.module.css";

export function CalendarPage() {
  return (
    <section className={styles.page}>
      <h1 className={styles.heading}>カレンダー</h1>
      <div className={styles.panel}>
        <p className={styles.placeholder}>カレンダーを表示する準備ができました</p>
      </div>
    </section>
  );
}
