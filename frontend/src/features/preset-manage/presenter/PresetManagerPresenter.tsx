import type { FormEvent } from "react";
import type { Category, Preset } from "../../../shared/api/types";
import { CategoryDot } from "../../../shared/ui/CategoryDot";
import type { PresetDraft } from "../container/PresetManager";
import styles from "./PresetManager.module.css";

type Props = {
  loading: boolean;
  loadError: boolean;
  presets: Preset[];
  categories: Category[];
  creating: boolean;
  editingId: string | null;
  draft: PresetDraft;
  error: string;
  pending: boolean;
  onDraftChange: (draft: PresetDraft) => void;
  onStartCreate: () => void;
  onStartEdit: (item: Preset) => void;
  onCancel: () => void;
  onSubmit: (event: FormEvent) => void;
  onArchive: (item: Preset) => void;
};

function PresetForm({
  categories,
  draft,
  pending,
  onDraftChange,
  onCancel,
  onSubmit,
}: {
  categories: Category[];
  draft: PresetDraft;
  pending: boolean;
  onDraftChange: (draft: PresetDraft) => void;
  onCancel: () => void;
  onSubmit: (event: FormEvent) => void;
}) {
  const selectedCategory = categories.find((item) => item.id === draft.categoryId);
  return (
    <form className={styles.form} onSubmit={onSubmit}>
      <label className={styles.field}>
        <span>タイトル</span>
        <input
          value={draft.title}
          maxLength={100}
          onChange={(event) => onDraftChange({ ...draft, title: event.target.value })}
          required
        />
      </label>
      <label className={styles.field}>
        <span>既定カテゴリ</span>
        <span className={styles.selectRow}>
          {selectedCategory ? <CategoryDot color={selectedCategory.color} /> : null}
          <select
            value={draft.categoryId}
            onChange={(event) => onDraftChange({ ...draft, categoryId: event.target.value })}
          >
            <option value="">なし</option>
            {categories.map((item) => (
              <option key={item.id} value={item.id}>
                {item.name}
              </option>
            ))}
          </select>
        </span>
      </label>
      <label className={styles.field}>
        <span>既定金額（任意）</span>
        <input
          type="number"
          min={-10000000}
          max={10000000}
          step={1}
          value={draft.amount}
          onChange={(event) => onDraftChange({ ...draft, amount: event.target.value })}
        />
      </label>
      <label className={styles.checkbox}>
        <input
          type="checkbox"
          checked={draft.exclude}
          onChange={(event) => onDraftChange({ ...draft, exclude: event.target.checked })}
        />
        <span>集計から除外</span>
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

export function PresetManagerPresenter(props: Props) {
  const categoryById = new Map(props.categories.map((item) => [item.id, item]));
  return (
    <div className={styles.wrapper}>
      <div className={styles.toolbar}>
        <p className={styles.lead}>よく使うタイトルを登録し、支出追加時に呼び出せます。</p>
        <button
          type="button"
          className={styles.primaryButton}
          disabled={props.pending || props.loading}
          onClick={props.onStartCreate}
        >
          プリセットを追加
        </button>
      </div>
      {props.error ? <p className={styles.error}>{props.error}</p> : null}
      {props.loadError ? (
        <p className={styles.error}>プリセットの読み込みに失敗しました。</p>
      ) : null}
      {props.loading ? <p className={styles.lead}>読み込み中</p> : null}
      {props.creating ? (
        <div className={styles.editor}>
          <PresetForm
            categories={props.categories}
            draft={props.draft}
            pending={props.pending}
            onDraftChange={props.onDraftChange}
            onCancel={props.onCancel}
            onSubmit={props.onSubmit}
          />
        </div>
      ) : null}
      {props.presets.length === 0 ? (
        <p className={styles.empty}>まだプリセットがありません</p>
      ) : null}
      <ul className={styles.list}>
        {props.presets.map((item) => {
          const category = item.default_category_id
            ? categoryById.get(item.default_category_id)
            : undefined;
          return (
            <li key={item.id} className={styles.row}>
              {props.editingId === item.id ? (
                <PresetForm
                  categories={props.categories}
                  draft={props.draft}
                  pending={props.pending}
                  onDraftChange={props.onDraftChange}
                  onCancel={props.onCancel}
                  onSubmit={props.onSubmit}
                />
              ) : (
                <>
                  <span className={styles.name}>
                    <span>{item.title}</span>
                    {category ? (
                      <span className={styles.meta}>
                        <CategoryDot color={category.color} />
                        {category.name}
                      </span>
                    ) : null}
                    {item.default_amount !== null ? (
                      <span className={styles.meta}>{item.default_amount}円</span>
                    ) : null}
                    {item.default_is_excluded ? <span className={styles.badge}>除外</span> : null}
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
                  </span>
                </>
              )}
            </li>
          );
        })}
      </ul>
    </div>
  );
}
