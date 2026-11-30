import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: () => undefined, refresh: () => undefined }),
  usePathname: () => "/",
  useSearchParams: () => new URLSearchParams(),
}));
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { createMemoryStore } from "../lib/db/memory";
import { createSessionForUser, hashPassword } from "../lib/auth";
import { resetStoreCache, setStoreForTests } from "../lib/db";
import { POST as checkoutPost } from "../app/api/checkout/route";
import { PATCH as contaPatch } from "../app/api/conta/route";
import { GET as confirmGet } from "../app/api/pairing/confirm/route";
import { startPairingByEmail } from "../lib/pairing";
import { accountNavItem, isCurrentNav, PRIMARY_NAV } from "../lib/site-nav";
import { pairingLoginPath } from "../lib/pairing-navigation";
import { auditActionLabel, explainUserError, orderStatusLabel } from "../lib/user-messages";
import { AuthForm } from "../components/AuthForm";
import { AccountPanel } from "../components/AccountPanel";

describe("mensagens para quem usa o site", () => {
  it("traduz códigos e preserva frases que já estão em português", () => {
    expect(explainUserError("senha_invalida")).toBe("A senha precisa ter entre 8 e 128 caracteres.");
    expect(explainUserError("rate_limited")).toMatch(/Muitas tentativas/);
    expect(explainUserError("e-mail ou senha inválidos")).toBe("e-mail ou senha inválidos");
    expect(explainUserError("codigo_desconhecido")).toBe("Não foi possível concluir. Tente de novo.");
    expect(orderStatusLabel("pending")).toBe("aguardando pagamento");
    expect(orderStatusLabel("paid")).toBe("pago");
    expect(auditActionLabel("pairing.confirm")).toBe("computador pareado");
  });
});

describe("navegação", () => {
  it("destaca instalar, loja e a conta", () => {
    expect(PRIMARY_NAV.map((item) => item.href)).toEqual([
      "/instalar-yami-os",
      "/loja",
      "/precos",
      "/painel",
      "/faq",
    ]);
    expect(accountNavItem(false)).toEqual({ href: "/entrar", label: "Entrar" });
    expect(accountNavItem(true)).toEqual({ href: "/conta", label: "Minha conta" });
    expect(isCurrentNav("/loja", "/loja")).toBe(true);
    expect(isCurrentNav("/precos", "/loja")).toBe(false);
  });
});

describe("pareamento no navegador", () => {
  afterEach(() => resetStoreCache());

  it("leva o login de volta para a página com o token", () => {
    expect(pairingLoginPath("abc 123")).toBe("/entrar?next=%2Fparear%3Ftoken%3Dabc%2520123");
  });

  it("não perde o token quando a pessoa ainda não entrou", async () => {
    const res = await confirmGet(new Request("http://localhost:3000/api/pairing/confirm?token=abc123"));
    expect(res.status).toBe(307);
    const next = new URL(res.headers.get("location") ?? "").searchParams.get("next");
    expect(next).toBe("/parear?token=abc123");
  });

  it("abre a página de confirmação quando o navegador já está logado", async () => {
    const store = createMemoryStore();
    setStoreForTests(store);
    const user = await store.createUser({
      id: "u1",
      email: "u@example.com",
      passwordHash: await hashPassword("senha-forte-123"),
    });
    await store.createOrder({ id: "o1", email: "u@example.com", amountBrl: 20 });
    await store.createLicense("o1", "YAMI-DEMO-KEY");
    const started = await startPairingByEmail(store, "u@example.com", "PC de casa");
    const { raw } = await createSessionForUser(user);
    const res = await confirmGet(new Request(
      `http://localhost:3000/api/pairing/confirm?token=${started.confirmToken}`,
      { headers: { cookie: `yami_session=${raw}`, accept: "text/html" } },
    ));
    expect(res.status).toBe(307);
    const url = new URL(res.headers.get("location") ?? "");
    expect(url.pathname).toBe("/parear");
    expect(url.searchParams.get("token")).toBe(started.confirmToken);
  });
});

describe("checkout e conta", () => {
  afterEach(() => {
    delete process.env.MP_MODE;
    delete process.env.SITE_URL;
    delete process.env.NEXT_PUBLIC_SITE_URL;
    resetStoreCache();
  });

  it("mostra a senha curta em português numa página, sem JSON cru", async () => {
    process.env.MP_MODE = "test";
    process.env.SITE_URL = "http://localhost:3000";
    process.env.NEXT_PUBLIC_SITE_URL = "http://localhost:3000";
    setStoreForTests(createMemoryStore());
    const body = new URLSearchParams({
      email: "nova@example.com",
      password: "curta",
      name: "Nova",
      accepted: "on",
    });
    const res = await checkoutPost(new Request("http://localhost:3000/api/checkout", {
      method: "POST",
      headers: {
        "content-type": "application/x-www-form-urlencoded",
        origin: "http://localhost:3000",
      },
      body,
    }));
    expect(res.status).toBe(400);
    expect(res.headers.get("content-type")).toContain("text/html");
    const html = await res.text();
    expect(html).toContain("senha precisa ter entre 8 e 128");
    expect(html).toContain("Voltar ao checkout");
    expect(html).not.toContain("senha_invalida");
  });

  it("recusa senha curta na conta com texto compreensível", async () => {
    const store = createMemoryStore();
    setStoreForTests(store);
    const user = await store.createUser({
      id: "u1",
      email: "u@example.com",
      passwordHash: await hashPassword("senha-antiga"),
      name: "Ana",
    });
    const { raw } = await createSessionForUser(user);
    const res = await contaPatch(new Request("http://localhost:3000/api/conta", {
      method: "PATCH",
      headers: { "content-type": "application/json", cookie: `yami_session=${raw}` },
      body: JSON.stringify({ name: "Ana", password: "curta" }),
    }));
    expect(res.status).toBe(400);
    expect((await res.json()).error).toBe("A senha precisa ter entre 8 e 128 caracteres.");
    expect((await store.getUserById("u1"))?.name).toBe("Ana");
  });
});

describe("formulários iniciais", () => {
  it("abre o cadastro quando o endereço pede e preserva o nome da conta", () => {
    const auth = renderToStaticMarkup(createElement(AuthForm, { initialMode: "register" }));
    expect(auth).toContain("Nome");
    expect(auth).toContain('aria-pressed="true"');

    const account = renderToStaticMarkup(createElement(AccountPanel, {
      name: "Ana",
      licenses: [],
      orders: [{ id: "o1", status: "pending", amountBrl: 20, paidAt: null, createdAt: "2026-11-01T00:00:00.000Z" }],
      devices: [],
      audit: [{ id: "a1", action: "auth.login", createdAt: "2026-11-01T00:00:00.000Z", meta: null }],
    }));
    expect(account).toContain("Ana");
    expect(account).toContain("Código do aplicativo");
    expect(account).toContain("aguardando pagamento");
    expect(account).toContain("entrada na conta");
  });
});
