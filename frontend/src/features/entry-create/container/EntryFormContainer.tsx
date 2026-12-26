import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createEntry, deleteEntry, updateEntry } from "../../../entities/entry/api";
import { listPresets } from "../../../entities/preset/api";
import type { Category, Entry } from "../../../shared/api/types";
import { parseEntryAmount } from "../amount";
import { EntryFormPresenter } from "../presenter/EntryFormPresenter";

type Props = {
  categories: Category[];
  onClose: () => void;
  initialDate?: string;
  entryToEdit?: Entry;
};

function todayString(): string {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

export function EntryFormContainer({ categories, onClose, initialDate, entryToEdit }: Props) {
  const queryClient = useQueryClient();
  const presetsQuery = useQuery({ queryKey: ["presets"], queryFn: listPresets });
  const presets = (presetsQuery.data ?? []).filter((item) => item.archived_at === null);
  const isEditing = entryToEdit !== undefined;
  const [title, setTitle] = useState(entryToEdit?.title ?? "");
  const [amount, setAmount] = useState(
    entryToEdit === undefined ? "" : String(Math.abs(entryToEdit.amount)),
  );
  const [isRefund, setIsRefund] = useState(entryToEdit !== undefined && entryToEdit.amount < 0);
  const [categoryId, setCategoryId] = useState(entryToEdit?.category_id ?? categories[0]?.id ?? "");
  const [spentOn, setSpentOn] = useState(entryToEdit?.spent_on ?? initialDate ?? todayString);
  const [memo, setMemo] = useState(entryToEdit?.memo ?? "");
  const [isExcluded, setIsExcluded] = useState(entryToEdit?.is_excluded ?? false);
  const [presetId, setPresetId] = useState("");
  const [error, setError] = useState("");
  const saveMutation = useMutation({
    mutationFn: async (input: {
      title: string;
      amount: number;
      category_id: string;
      spent_on: string;
      memo: string | null;
      is_excluded: boolean;
    }) => {
      if (entryToEdit) {
        return updateEntry(entryToEdit.id, input);
      }
      return createEntry(input);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      await queryClient.invalidateQueries({ queryKey: ["entries"] });
      await queryClient.invalidateQueries({ queryKey: ["trend"] });
      onClose();
    },
    onError: (caught) => {
      setError(caught instanceof Error ? caught.message : "保存に失敗しました");
    },
  });
  const deleteMutation = useMutation({
    mutationFn: () => {
      if (!entryToEdit) {
        return Promise.resolve();
      }
      return deleteEntry(entryToEdit.id);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["dashboard"] });
      await queryClient.invalidateQueries({ queryKey: ["entries"] });
      await queryClient.invalidateQueries({ queryKey: ["trend"] });
      onClose();
    },
    onError: (caught) => {
      setError(caught instanceof Error ? caught.message : "削除に失敗しました");
    },
  });

  function handlePresetSelect(nextPresetId: string) {
    setPresetId(nextPresetId);
    const preset = presets.find((item) => item.id === nextPresetId);
    if (!preset) {
      return;
    }
    setTitle(preset.title);
    if (
      preset.default_category_id &&
      categories.some((item) => item.id === preset.default_category_id)
    ) {
      setCategoryId(preset.default_category_id);
    }
    if (preset.default_amount !== null) {
      setAmount(String(Math.abs(preset.default_amount)));
      setIsRefund(preset.default_amount < 0);
    }
    setIsExcluded(preset.default_is_excluded);
  }

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    setError("");
    const parsed = parseEntryAmount(amount, isRefund);
    if (!parsed.ok) {
      setError(parsed.message);
      return;
    }
    saveMutation.mutate({
      title,
      amount: parsed.value,
      category_id: categoryId,
      spent_on: spentOn,
      memo: memo === "" ? null : memo,
      is_excluded: isExcluded,
    });
  }

  function handleDelete() {
    if (!entryToEdit) {
      return;
    }
    if (!window.confirm("この支出を削除しますか？")) {
      return;
    }
    deleteMutation.mutate();
  }

  return (
    <EntryFormPresenter
      dialogTitle={isEditing ? "編集" : "新規追加"}
      categories={categories}
      presets={presets}
      presetId={presetId}
      onPresetSelect={handlePresetSelect}
      title={title}
      amount={amount}
      isRefund={isRefund}
      categoryId={categoryId}
      spentOn={spentOn}
      memo={memo}
      isExcluded={isExcluded}
      isEditing={isEditing}
      error={error}
      pending={saveMutation.isPending || deleteMutation.isPending}
      onTitleChange={setTitle}
      onAmountChange={setAmount}
      onRefundChange={setIsRefund}
      onCategoryChange={setCategoryId}
      onSpentOnChange={setSpentOn}
      onMemoChange={setMemo}
      onExcludedChange={setIsExcluded}
      onSubmit={handleSubmit}
      onDelete={handleDelete}
      onClose={onClose}
    />
  );
}
