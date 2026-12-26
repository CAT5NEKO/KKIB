import { describe, expect, it, vi } from "vite-plus/test";
import { listEntries, listRecentEntries } from "./api";

vi.mock("../../shared/api/deviceKey", () => ({
  signProof: async () => "proof",
}));

function requestURL(input: RequestInfo | URL) {
  if (typeof input === "string") {
    return input;
  }
  if (input instanceof URL) {
    return input.toString();
  }
  return input.url;
}

function entry(id: string, spentOn: string) {
  return {
    id,
    title: "ランチ",
    amount: 1000,
    category_id: "category-1",
    spent_on: spentOn,
    memo: null,
    is_excluded: false,
    effective_excluded: false,
    created_at: "2026-12-26T00:00:00Z",
    updated_at: "2026-12-26T00:00:00Z",
  };
}

describe("entries API pagination", () => {
  it("next_cursorがある限り全ページを取得する", async () => {
    const requested: string[] = [];
    globalThis.fetch = async (input) => {
      const url = requestURL(input);
      requested.push(url);
      if (url.includes("cursor=page-2")) {
        return new Response(
          JSON.stringify({ items: [entry("3", "2026-12-03")], next_cursor: null }),
        );
      }
      return new Response(
        JSON.stringify({
          items: [entry("1", "2026-12-01"), entry("2", "2026-12-02")],
          next_cursor: "page-2",
        }),
      );
    };
    const items = await listEntries("2026-12-01", "2026-12-31");
    expect(items.map((item) => item.id)).toEqual(["1", "2", "3"]);
    expect(requested).toHaveLength(2);
    expect(requested[1]).toContain("cursor=page-2");
  });

  it("直近記録はlimitを指定して1ページだけ取得する", async () => {
    let requested = "";
    globalThis.fetch = async (input) => {
      requested = requestURL(input);
      return new Response(
        JSON.stringify({ items: [entry("1", "2026-12-01")], next_cursor: "next" }),
      );
    };
    const items = await listRecentEntries("2026-12-01", "2026-12-31", 5);
    expect(items).toHaveLength(1);
    expect(requested).toContain("limit=5");
    expect(requested).not.toContain("cursor=");
  });
});
