import type { FormEvent } from "react";
import { IconChevronDown } from "@tabler/icons-react";
import type { Category, Preset } from "../../../shared/api/types";
import { MAX_MEMO_LENGTH, MAX_TITLE_LENGTH } from "../../../shared/config/limits";
import { CategoryDot } from "../../../shared/ui/CategoryDot";
import styles from "./EntryForm.module.css";

type Props = {
  dialogTitle: string;
  categories: Category[];
  presets: Preset[];
  presetId: string;
  onPresetSelect: (presetId: string) => void;
  title: string;
  amount: string;
  isRefund: boolean;
  categoryId: string;
  spentOn: string;
  memo: string;
  isExcluded: boolean;
  error: string;
  pending: boolean;
  isEditing: boolean;
  onTitleChange: (value: string) => void;
  onAmountChange: (value: string) => void;
  onRefundChange: (value: boolean) => void;
  onCategoryChange: (value: string) => void;
  onSpentOnChange: (value: string) => void;
  onMemoChange: (value: string) => void;
  onExcludedChange: (value: boolean) => void;
  onSubmit: (event: FormEvent) => void;
  onDelete: () => void;
  onClose: () => void;
};

export function EntryFormPresenter(props: Props) {
  const selectedCategory = props.categories.find((item) => item.id === props.categoryId);
  return (
    <div className={styles.overlay} role="presentation">
      <div className={styles.dialog} role="dialog" aria-modal="true" aria-label={props.dialogTitle}>
        <h2 className={styles.title}>{props.dialogTitle}</h2>
        <form className={styles.form} onSubmit={props.onSubmit}>
          {props.presets.length > 0 ? (
            <div className={styles.field}>
              <select
                aria-label="プリセット"
                value={props.presetId}
                onChange={(event) => props.onPresetSelect(event.target.value)}
              >
                <option value="">プリセットを選択</option>
                {props.presets.map((item) => (
                  <option key={item.id} value={item.id}>
                    {item.title}
                  </option>
                ))}
              </select>
            </div>
          ) : null}
          <label className={styles.field}>
            <span>タイトル</span>
            <input
              value={props.title}
              onChange={(event) => props.onTitleChange(event.target.value)}
              maxLength={MAX_TITLE_LENGTH}
              required
            />
          </label>
          <div className={styles.field}>
            <div className={styles.amountField}>
              <input
                type="text"
                inputMode="numeric"
                pattern="[0-9]*"
                placeholder="0"
                aria-label="金額"
                value={props.amount}
                onChange={(event) => props.onAmountChange(event.target.value)}
                required
              />
              <span className={styles.amountSuffix}>円</span>
            </div>
          </div>
          <div className={styles.field}>
            <div className={styles.directionGroup} role="radiogroup" aria-label="お金の向き">
              <button
                type="button"
                role="radio"
                aria-checked={!props.isRefund}
                className={!props.isRefund ? styles.directionActive : styles.direction}
                onClick={() => props.onRefundChange(false)}
              >
                支払い
              </button>
              <button
                type="button"
                role="radio"
                aria-checked={props.isRefund}
                className={props.isRefund ? styles.directionActive : styles.direction}
                onClick={() => props.onRefundChange(true)}
              >
                払い戻し
              </button>
            </div>
          </div>
          <div className={styles.field}>
            <span className={styles.categoryField}>
              {selectedCategory ? <CategoryDot color={selectedCategory.color} size="md" /> : null}
              <select
                aria-label="カテゴリ"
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
              <IconChevronDown size={18} className={styles.categoryChevron} aria-hidden="true" />
            </span>
          </div>
          <div className={styles.field}>
            <input
              type="date"
              aria-label="日付"
              value={props.spentOn}
              onChange={(event) => props.onSpentOnChange(event.target.value)}
              required
            />
          </div>
          <label className={styles.field}>
            <span>メモ（任意）</span>
            <textarea
              value={props.memo}
              onChange={(event) => props.onMemoChange(event.target.value)}
              maxLength={MAX_MEMO_LENGTH}
              rows={6}
            />
            <span className={styles.counter}>
              {props.memo.length}/{MAX_MEMO_LENGTH}
            </span>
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
            {props.isEditing ? (
              <button
                type="button"
                className={styles.deleteButton}
                disabled={props.pending}
                onClick={props.onDelete}
              >
                削除
              </button>
            ) : null}
            <span className={styles.actionSpacer} />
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
