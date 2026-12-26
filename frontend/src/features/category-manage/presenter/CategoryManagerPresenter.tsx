import type { FormEvent } from "react";
import type { Category } from "../../../shared/api/types";
import { CategoryDot } from "../../../shared/ui/CategoryDot";
import type { CategoryDraft } from "../container/CategoryManager";
import styles from "./CategoryManager.module.css";

const palette = [
  { id: "red", label: "赤系" },
  { id: "orange", label: "橙系" },
  { id: "amber", label: "黄系" },
  { id: "green", label: "緑系" },
  { id: "teal", label: "青緑系" },
  { id: "cyan", label: "水色系" },
  { id: "blue", label: "青系" },
  { id: "indigo", label: "藍系" },
  { id: "violet", label: "紫系" },
  { id: "purple", label: "赤紫系" },
  { id: "pink", label: "桃系" },
  { id: "brown", label: "茶系" },
  { id: "gray", label: "灰系" },
];

type Props = {
  loading: boolean;
  loadError: boolean;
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
      <div className={styles.field}>
        <span>色</span>
        <div className={styles.colorPalette} role="radiogroup" aria-label="カテゴリの色">
          {palette.map((color) => {
            const selected = draft.color === color.id;
            return (
              <button
                key={color.id}
                type="button"
                role="radio"
                aria-checked={selected}
                aria-label={color.label}
                className={selected ? styles.swatchSelected : styles.swatch}
                onClick={() => onDraftChange({ ...draft, color: color.id })}
              >
                <CategoryDot color={color.id} size="md" />
              </button>
            );
          })}
        </div>
      </div>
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
        <button
          type="button"
          className={styles.primaryButton}
          disabled={props.pending || props.loading}
          onClick={props.onStartCreate}
        >
          カテゴリを追加
        </button>
      </div>
      {props.error ? <p className={styles.error}>{props.error}</p> : null}
      {props.loadError ? <p className={styles.error}>カテゴリの読み込みに失敗しました。</p> : null}
      {props.loading ? <p className={styles.lead}>読み込み中</p> : null}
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
