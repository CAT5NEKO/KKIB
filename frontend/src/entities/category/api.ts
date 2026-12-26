import { apiFetch } from "../../shared/api/client";
import type { Category } from "../../shared/api/types";

export async function listCategories(): Promise<Category[]> {
  const response = await apiFetch<{ items: Category[] }>("/api/categories");
  return response.items;
}
