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

type EntryPageResponse = {
  items: Entry[];
  next_cursor: string | null;
};

async function listEntriesPage(
  from: string,
  to: string,
  options: { limit?: number; cursor?: string } = {},
): Promise<EntryPageResponse> {
  const params = new URLSearchParams({ from, to });
  if (options.limit !== undefined) {
    params.set("limit", String(options.limit));
  }
  if (options.cursor) {
    params.set("cursor", options.cursor);
  }
  return apiFetch<EntryPageResponse>(`/api/entries?${params.toString()}`);
}

export async function listEntries(from: string, to: string): Promise<Entry[]> {
  const items: Entry[] = [];
  let cursor: string | undefined;
  for (;;) {
    const page = await listEntriesPage(from, to, { cursor });
    items.push(...page.items);
    if (!page.next_cursor || page.next_cursor === cursor) {
      break;
    }
    cursor = page.next_cursor;
  }
  return items;
}

export async function listRecentEntries(from: string, to: string, limit: number): Promise<Entry[]> {
  const page = await listEntriesPage(from, to, { limit });
  return page.items;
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
