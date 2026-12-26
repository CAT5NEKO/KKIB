import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { listCategories } from "../../../entities/category/api";
import { createPreset, listPresets, updatePreset } from "../../../entities/preset/api";
import type { Preset } from "../../../shared/api/types";
import { ApiError } from "../../../shared/api/client";
import { PresetManagerPresenter } from "../presenter/PresetManagerPresenter";

export type PresetDraft = {
  title: string;
  categoryId: string;
  amount: string;
  exclude: boolean;
};

const emptyDraft: PresetDraft = { title: "", categoryId: "", amount: "", exclude: false };

export function PresetManager() {
  const queryClient = useQueryClient();
  const presetsQuery = useQuery({ queryKey: ["presets"], queryFn: listPresets });
  const categoriesQuery = useQuery({
    queryKey: ["categories"],
    queryFn: () => listCategories(false),
  });
  const [editingId, setEditingId] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);
  const [draft, setDraft] = useState<PresetDraft>(emptyDraft);
  const [error, setError] = useState("");

  const saveMutation = useMutation({
    mutationFn: async (values: { id: string | null; draft: PresetDraft }) => {
      const parsedAmount = values.draft.amount === "" ? null : Number(values.draft.amount);
      if (parsedAmount !== null && !Number.isInteger(parsedAmount)) {
        throw new Error("金額は整数で入力してください");
      }
      if (values.id) {
        return updatePreset(values.id, {
          title: values.draft.title,
          default_category_id: values.draft.categoryId === "" ? null : values.draft.categoryId,
          clear_category: values.draft.categoryId === "",
          default_amount: parsedAmount,
          default_is_excluded: values.draft.exclude,
        });
      }
      return createPreset({
        title: values.draft.title,
        default_category_id: values.draft.categoryId === "" ? null : values.draft.categoryId,
        default_amount: parsedAmount,
        default_is_excluded: values.draft.exclude,
      });
    },
    onSuccess: async () => {
      setEditingId(null);
      setCreating(false);
      setDraft(emptyDraft);
      setError("");
      await queryClient.invalidateQueries({ queryKey: ["presets"] });
    },
    onError: (caught) => {
      setError(
        caught instanceof ApiError || caught instanceof Error
          ? caught.message
          : "保存に失敗しました",
      );
    },
  });

  const archiveMutation = useMutation({
    mutationFn: (item: Preset) => updatePreset(item.id, { archived: item.archived_at === null }),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["presets"] });
    },
    onError: (caught) => {
      setError(caught instanceof ApiError ? caught.message : "更新に失敗しました");
    },
  });

  function startEdit(item: Preset) {
    setCreating(false);
    setEditingId(item.id);
    setDraft({
      title: item.title,
      categoryId: item.default_category_id ?? "",
      amount: item.default_amount === null ? "" : String(item.default_amount),
      exclude: item.default_is_excluded,
    });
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
    <PresetManagerPresenter
      loading={presetsQuery.isPending || categoriesQuery.isPending}
      loadError={presetsQuery.isError || categoriesQuery.isError}
      presets={presetsQuery.data ?? []}
      categories={categoriesQuery.data ?? []}
      creating={creating}
      editingId={editingId}
      draft={draft}
      error={error}
      pending={saveMutation.isPending || archiveMutation.isPending}
      onDraftChange={setDraft}
      onStartCreate={startCreate}
      onStartEdit={startEdit}
      onCancel={cancelEdit}
      onSubmit={handleSubmit}
      onArchive={(item) => archiveMutation.mutate(item)}
    />
  );
}
