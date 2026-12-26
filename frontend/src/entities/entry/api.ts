import { apiFetch } from "../../shared/api/client";
import type { Entry } from "../../shared/api/types";

export type EntryInput = {
  title: string;
  amount: number;
  category_id: string;
  spent_on: string;
  memo?: string | null;
  is_excluded?: boolean;
};

export async function listEntries(from: string, to: string): Promise<Entry[]> {
  const response = await apiFetch<{ items: Entry[] }>(
    `/api/entries?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`,
  );
  return response.items;
}

export async function createEntry(input: EntryInput): Promise<Entry> {
  const response = await apiFetch<{ entry: Entry }>("/api/entries", {
    method: "POST",
    body: input,
  });
  return response.entry;
}

export async function updateEntry(entryId: string, input: Partial<EntryInput>): Promise<Entry> {
  const response = await apiFetch<{ entry: Entry }>(`/api/entries/${encodeURIComponent(entryId)}`, {
    method: "PATCH",
    body: input,
  });
  return response.entry;
}

export async function deleteEntry(entryId: string): Promise<void> {
  await apiFetch(`/api/entries/${encodeURIComponent(entryId)}`, { method: "DELETE" });
}
