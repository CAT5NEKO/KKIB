import { describe, expect, it } from "vite-plus/test";
import { parseEntryAmount } from "./amount";

describe("parseEntryAmount", () => {
  it("支払いは正の値になる", () => {
    expect(parseEntryAmount("1200", false)).toEqual({ ok: true, value: 1200 });
  });

  it("払い戻しは負の値になる", () => {
    expect(parseEntryAmount("500", true)).toEqual({ ok: true, value: -500 });
  });

  it("1000万円の境界を受け付ける", () => {
    expect(parseEntryAmount("10000000", false)).toEqual({ ok: true, value: 10000000 });
  });

  it("1000万円を超える値は拒否する", () => {
    expect(parseEntryAmount("10000001", false).ok).toBe(false);
  });

  it("小数や符号付きの直接入力を拒否する", () => {
    for (const input of ["", "-100", "12.5", "abc", " 1 2 "]) {
      expect(parseEntryAmount(input, false).ok).toBe(false);
    }
  });
});
