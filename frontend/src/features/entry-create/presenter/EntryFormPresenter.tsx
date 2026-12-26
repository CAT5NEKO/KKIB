import type { FormEvent } from "react";
import type { Category } from "../../../shared/api/types";
import { CategoryDot } from "../../../shared/ui/CategoryDot";
import styles from "./EntryForm.module.css";

type Props = {
  categories: Category[];
  title: string;
  amount: string;
  categoryId: string;
  spentOn: string;
  memo: string;
  isExcluded: boolean;
  error: string;
  pending: boolean;
  onTitleChange: (value: string) => void;
  onAmountChange: (value: string) => void;
  onCategoryChange: (value: string) => void;
  onSpentOnChange: (value: string) => void;
  onMemoChange: (value: string) => void;
  onExcludedChange: (value: boolean) => void;
  onSubmit: (event: FormEvent) => void;
  onClose: () => void;
};

export function EntryFormPresenter(props: Props) {
  const selectedCategory = props.categories.find((item) => item.id === props.categoryId);
  return (
    <div className={styles.overlay} role="presentation">
      <div className={styles.dialog} role="dialog" aria-modal="true" aria-label="新規追加">
        <h2 className={styles.title}>新規追加</h2>
        <form className={styles.form} onSubmit={props.onSubmit}>
          <label className={styles.field}>
            <span>タイトル</span>
            <input
              value={props.title}
              onChange={(event) => props.onTitleChange(event.target.value)}
              maxLength={100}
              required
            />
          </label>
          <label className={styles.field}>
            <span>金額</span>
            <input
              type="number"
              min={-10000000}
              max={10000000}
              step={1}
              value={props.amount}
              onChange={(event) => props.onAmountChange(event.target.value)}
              required
            />
          </label>
          <label className={styles.field}>
            <span>カテゴリ</span>
            <span className={styles.categoryField}>
              {selectedCategory ? <CategoryDot color={selectedCategory.color} /> : null}
              <select
                value={props.categoryId}
                onChange={(event) => props.onCategoryChange(event.target.value)}
                required
              >
                {props.categories.map((item) => (
                  <option key={item.id} value={item.id}>
                    {item.name}
                    {item.exclude_from_total ? "（除外）" : ""}
                  </option>
                ))}
              </select>
            </span>
          </label>
          <label className={styles.field}>
            <span>日付</span>
            <input
              type="date"
              value={props.spentOn}
              onChange={(event) => props.onSpentOnChange(event.target.value)}
              required
            />
          </label>
          <label className={styles.field}>
            <span>メモ</span>
            <textarea
              value={props.memo}
              onChange={(event) => props.onMemoChange(event.target.value)}
              maxLength={2000}
            />
          </label>
          <label className={styles.checkbox}>
            <input
              type="checkbox"
              checked={props.isExcluded}
              onChange={(event) => props.onExcludedChange(event.target.checked)}
            />
            <span>集計から除外</span>
          </label>
          {props.error ? <p className={styles.error}>{props.error}</p> : null}
          <div className={styles.actions}>
            <button type="button" className={styles.secondaryButton} onClick={props.onClose}>
              キャンセル
            </button>
            <button type="submit" className={styles.primaryButton} disabled={props.pending}>
              保存
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
