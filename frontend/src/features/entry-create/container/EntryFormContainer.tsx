import { useState, type FormEvent } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { createEntry } from "../../../entities/entry/api";
import type { Category } from "../../../shared/api/types";
import { EntryFormPresenter } from "../presenter/EntryFormPresenter";

type Props = {
  categories: Category[];
  onClose: () => void;
};

function todayString(): string {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

export function EntryFormContainer({ categories, onClose }: Props) {
  const queryClient = useQueryClient();
  const [title, setTitle] = useState("");
  const [amount, setAmount] = useState("");
  const [categoryId, setCategoryId] = useState(categories[0]?.id ?? "");
  const [spentOn, setSpentOn] = useState(todayString);
  const [memo, setMemo] = useState("");
  const [isExcluded, setIsExcluded] = useState(false);
  const [error, setError] = useState("");
  const mutation = useMutation({
    mutationFn: createEntry,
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

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    setError("");
    const parsedAmount = Number(amount);
    if (!Number.isInteger(parsedAmount)) {
      setError("金額は整数で入力してください");
      return;
    }
    mutation.mutate({
      title,
      amount: parsedAmount,
      category_id: categoryId,
      spent_on: spentOn,
      memo: memo === "" ? null : memo,
      is_excluded: isExcluded,
    });
  }

  return (
    <EntryFormPresenter
      categories={categories}
      title={title}
      amount={amount}
      categoryId={categoryId}
      spentOn={spentOn}
      memo={memo}
      isExcluded={isExcluded}
      error={error}
      pending={mutation.isPending}
      onTitleChange={setTitle}
      onAmountChange={setAmount}
      onCategoryChange={setCategoryId}
      onSpentOnChange={setSpentOn}
      onMemoChange={setMemo}
      onExcludedChange={setIsExcluded}
      onSubmit={handleSubmit}
      onClose={onClose}
    />
  );
}
