import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createCategory,
  deleteCategory,
  listCategories,
  updateCategory,
} from "../../../entities/category/api";
import type { Category } from "../../../shared/api/types";
import { ApiError } from "../../../shared/api/client";
import { CategoryManagerPresenter } from "../presenter/CategoryManagerPresenter";

export type CategoryDraft = {
  name: string;
  color: string;
  excludeFromTotal: boolean;
};

const emptyDraft: CategoryDraft = {
  name: "",
  color: "gray",
  excludeFromTotal: false,
};

export function CategoryManager() {
  const queryClient = useQueryClient();
  const categoriesQuery = useQuery({
    queryKey: ["categories"],
    queryFn: () => listCategories(true),
  });
  const [editingId, setEditingId] = useState<string | null>(null);
  const [draft, setDraft] = useState<CategoryDraft>(emptyDraft);
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState("");

  const saveMutation = useMutation({
    mutationFn: async (values: { id: string | null; draft: CategoryDraft }) => {
      if (values.id) {
        return updateCategory(values.id, {
          name: values.draft.name,
          color: values.draft.color,
          exclude_from_total: values.draft.excludeFromTotal,
        });
      }
      return createCategory({
        name: values.draft.name,
        color: values.draft.color,
        exclude_from_total: values.draft.excludeFromTotal,
      });
    },
    onSuccess: async () => {
      setEditingId(null);
      setCreating(false);
      setDraft(emptyDraft);
      setError("");
      await queryClient.invalidateQueries({ queryKey: ["categories"] });
      await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
    },
    onError: (caught) => {
      setError(caught instanceof ApiError ? caught.message : "保存に失敗しました");
    },
  });

  const archiveMutation = useMutation({
    mutationFn: (item: Category) =>
      updateCategory(item.id, { archived: item.archived_at === null }),
    onSuccess: async () => {
      setError("");
      await queryClient.invalidateQueries({ queryKey: ["categories"] });
      await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
    },
    onError: (caught) => {
      setError(caught instanceof ApiError ? caught.message : "更新に失敗しました");
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (categoryId: string) => deleteCategory(categoryId),
    onSuccess: async () => {
      setError("");
      await queryClient.invalidateQueries({ queryKey: ["categories"] });
    },
    onError: (caught) => {
      setError(caught instanceof ApiError ? caught.message : "削除に失敗しました");
    },
  });

  function startEdit(item: Category) {
    setCreating(false);
    setEditingId(item.id);
    setDraft({ name: item.name, color: item.color, excludeFromTotal: item.exclude_from_total });
    setError("");
  }

  function startCreate() {
    setEditingId(null);
    setCreating(true);
    setDraft(emptyDraft);
    setError("");
  }

  function cancelEdit() {
    setEditingId(null);
    setCreating(false);
    setDraft(emptyDraft);
    setError("");
  }

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    saveMutation.mutate({ id: editingId, draft });
  }

  return (
    <CategoryManagerPresenter
      loading={categoriesQuery.isPending}
      loadError={categoriesQuery.isError}
      categories={categoriesQuery.data ?? []}
      creating={creating}
      editingId={editingId}
      draft={draft}
      error={error}
      pending={saveMutation.isPending || archiveMutation.isPending || deleteMutation.isPending}
      onDraftChange={setDraft}
      onStartCreate={startCreate}
      onStartEdit={startEdit}
      onCancel={cancelEdit}
      onSubmit={handleSubmit}
      onArchive={(item) => archiveMutation.mutate(item)}
      onDelete={(item) => {
        if (window.confirm(`${item.name}を削除しますか？`)) {
          deleteMutation.mutate(item.id);
        }
      }}
    />
  );
}
