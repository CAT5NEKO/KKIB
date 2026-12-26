import { render, screen } from "@testing-library/react";
import { createMemoryHistory, RouterProvider } from "@tanstack/react-router";
import { describe, expect, it } from "vite-plus/test";
import { createAppRouter } from "./router";

function renderPath(path: string) {
  const router = createAppRouter(createMemoryHistory({ initialEntries: [path] }));
  return render(<RouterProvider router={router} />);
}

describe("App", () => {
  it("ログイン画面にメールアドレスとパスワードの入力欄を表示する", async () => {
    renderPath("/login");
    expect(await screen.findByLabelText("メールアドレス")).toBeInTheDocument();
    expect(screen.getByLabelText("パスワード")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "続ける" })).toBeInTheDocument();
  });

  it("未認証でホームへアクセスするとログイン画面へ遷移する", async () => {
    globalThis.fetch = async () =>
      new Response(JSON.stringify({ error: { code: "unauthenticated" } }), { status: 401 });
    renderPath("/");
    expect(await screen.findByLabelText("メールアドレス")).toBeInTheDocument();
  });
});
