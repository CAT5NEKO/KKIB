import { apiFetch } from "../../shared/api/client";
import type { Preset } from "../../shared/api/types";

export type PresetInput = {
  title?: string;
  default_category_id?: string | null;
  clear_category?: boolean;
  default_amount?: number | null;
  default_is_excluded?: boolean;
  archived?: boolean;
};

export async function listPresets(): Promise<Preset[]> {
  const response = await apiFetch<{ items: Preset[] }>("/api/presets");
  return response.items;
}

export async function createPreset(input: PresetInput): Promise<Preset> {
  const response = await apiFetch<{ preset: Preset }>("/api/presets", {
    method: "POST",
    body: input,
  });
  return response.preset;
}

export async function updatePreset(presetId: string, input: PresetInput): Promise<Preset> {
  const response = await apiFetch<{ preset: Preset }>(
    `/api/presets/${encodeURIComponent(presetId)}`,
    {
      method: "PATCH",
      body: input,
    },
  );
  return response.preset;
}
