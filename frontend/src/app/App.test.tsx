import { render, screen } from "@testing-library/react";
import { createMemoryHistory, RouterProvider } from "@tanstack/react-router";
import { describe, expect, it } from "vite-plus/test";
import { createAppRouter } from "./router";

function renderPath(path: string) {
  const router = createAppRouter(createMemoryHistory({ initialEntries: [path] }));
  return render(<RouterProvider router={router} />);
}

describe("AppShell", () => {
  it("ホーム画面に日付と新規追加ボタンを表示する", async () => {
    renderPath("/");
    expect(await screen.findByRole("button", { name: "新規追加" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "今月の実質支出" })).toBeInTheDocument();
  });

  it("カレンダー画面へ遷移できる", async () => {
    renderPath("/calendar");
    expect(await screen.findByRole("heading", { name: "カレンダー" })).toBeInTheDocument();
  });
});
