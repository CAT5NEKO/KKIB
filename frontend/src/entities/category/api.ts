import { apiFetch } from "../../shared/api/client";
import type { Category } from "../../shared/api/types";

export type CategoryInput = {
  name?: string;
  color?: string;
  exclude_from_total?: boolean;
  archived?: boolean;
};

export async function listCategories(includeArchived = false): Promise<Category[]> {
  const query = includeArchived ? "?include_archived=true" : "";
  const response = await apiFetch<{ items: Category[] }>(`/api/categories${query}`);
  return response.items;
}

export async function createCategory(input: CategoryInput): Promise<Category> {
  const response = await apiFetch<{ category: Category }>("/api/categories", {
    method: "POST",
    body: input,
  });
  return response.category;
}

export async function updateCategory(categoryId: string, input: CategoryInput): Promise<Category> {
  const response = await apiFetch<{ category: Category }>(
    `/api/categories/${encodeURIComponent(categoryId)}`,
    {
      method: "PATCH",
      body: input,
    },
  );
  return response.category;
}

export async function deleteCategory(categoryId: string): Promise<void> {
  await apiFetch(`/api/categories/${encodeURIComponent(categoryId)}`, { method: "DELETE" });
}
