import type { FormEvent } from "react";
import type { Category } from "../../../shared/api/types";
import { CategoryDot } from "../../../shared/ui/CategoryDot";
import type { CategoryDraft } from "../container/CategoryManager";
import styles from "./CategoryManager.module.css";

const palette = [
  "red",
  "orange",
  "amber",
  "green",
  "teal",
  "cyan",
  "blue",
  "indigo",
  "violet",
  "purple",
  "pink",
  "brown",
  "gray",
];

type Props = {
  categories: Category[];
  creating: boolean;
  editingId: string | null;
  draft: CategoryDraft;
  error: string;
  pending: boolean;
  onDraftChange: (draft: CategoryDraft) => void;
  onStartCreate: () => void;
  onStartEdit: (item: Category) => void;
  onCancel: () => void;
  onSubmit: (event: FormEvent) => void;
  onArchive: (item: Category) => void;
  onDelete: (item: Category) => void;
};

function CategoryForm({
  draft,
  pending,
  onDraftChange,
  onCancel,
  onSubmit,
}: {
  draft: CategoryDraft;
  pending: boolean;
  onDraftChange: (draft: CategoryDraft) => void;
  onCancel: () => void;
  onSubmit: (event: FormEvent) => void;
}) {
  return (
    <form className={styles.form} onSubmit={onSubmit}>
      <label className={styles.field}>
        <span>カテゴリ名</span>
        <input
          value={draft.name}
          maxLength={30}
          onChange={(event) => onDraftChange({ ...draft, name: event.target.value })}
          required
        />
      </label>
      <label className={styles.field}>
        <span>色</span>
        <span className={styles.colorField}>
          <CategoryDot color={draft.color} />
          <select
            value={draft.color}
            onChange={(event) => onDraftChange({ ...draft, color: event.target.value })}
          >
            {palette.map((color) => (
              <option key={color} value={color}>
                {color}
              </option>
            ))}
          </select>
        </span>
      </label>
      <label className={styles.checkbox}>
        <input
          type="checkbox"
          checked={draft.excludeFromTotal}
          onChange={(event) => onDraftChange({ ...draft, excludeFromTotal: event.target.checked })}
        />
        <span>常に集計から除外</span>
      </label>
      <div className={styles.actions}>
        <button type="button" className={styles.secondaryButton} onClick={onCancel}>
          キャンセル
        </button>
        <button type="submit" className={styles.primaryButton} disabled={pending}>
          保存
        </button>
      </div>
    </form>
  );
}

export function CategoryManagerPresenter(props: Props) {
  return (
    <div className={styles.wrapper}>
      <div className={styles.toolbar}>
        <p className={styles.lead}>カテゴリの追加・編集・アーカイブ・削除ができます。</p>
        <button type="button" className={styles.primaryButton} onClick={props.onStartCreate}>
          カテゴリを追加
        </button>
      </div>
      {props.error ? <p className={styles.error}>{props.error}</p> : null}
      {props.creating ? (
        <div className={styles.editor}>
          <CategoryForm
            draft={props.draft}
            pending={props.pending}
            onDraftChange={props.onDraftChange}
            onCancel={props.onCancel}
            onSubmit={props.onSubmit}
          />
        </div>
      ) : null}
      <ul className={styles.list}>
        {props.categories.map((item) => (
          <li key={item.id} className={styles.row}>
            {props.editingId === item.id ? (
              <CategoryForm
                draft={props.draft}
                pending={props.pending}
                onDraftChange={props.onDraftChange}
                onCancel={props.onCancel}
                onSubmit={props.onSubmit}
              />
            ) : (
              <>
                <span className={styles.name}>
                  <CategoryDot color={item.color} />
                  <span>{item.name}</span>
                  {item.exclude_from_total ? <span className={styles.badge}>除外</span> : null}
                  {item.archived_at ? <span className={styles.badge}>アーカイブ済み</span> : null}
                </span>
                <span className={styles.rowActions}>
                  <button
                    type="button"
                    className={styles.secondaryButton}
                    onClick={() => props.onStartEdit(item)}
                  >
                    編集
                  </button>
                  <button
                    type="button"
                    className={styles.secondaryButton}
                    onClick={() => props.onArchive(item)}
                  >
                    {item.archived_at ? "復元" : "アーカイブ"}
                  </button>
                  <button
                    type="button"
                    className={styles.dangerButton}
                    onClick={() => props.onDelete(item)}
                  >
                    削除
                  </button>
                </span>
              </>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
}
