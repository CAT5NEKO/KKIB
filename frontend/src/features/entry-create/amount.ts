import { MAX_ENTRY_AMOUNT } from "../../shared/config/limits";

export type ParsedAmount = { ok: true; value: number } | { ok: false; message: string };

export function parseEntryAmount(input: string, isRefund: boolean): ParsedAmount {
  const trimmed = input.trim();
  if (!/^[0-9]+$/.test(trimmed)) {
    return { ok: false, message: "金額は0以上の整数で入力してください" };
  }
  const value = Number(trimmed);
  if (!Number.isSafeInteger(value) || value > MAX_ENTRY_AMOUNT) {
    return { ok: false, message: "金額は1000万円以内で入力してください" };
  }
  return { ok: true, value: isRefund ? -value : value };
}
