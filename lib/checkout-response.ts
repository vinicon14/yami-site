import { NextResponse } from "next/server";

function escapeHtml(value: string): string {
  return value
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

export function wantsCheckoutJson(req: Request): boolean {
  const type = req.headers.get("content-type") ?? "";
  return type.includes("application/json");
}

/** Formulário clássico recebe uma página em português. Cliente JSON continua recebendo JSON. */
export function checkoutError(req: Request, message: string, status: number): Response {
  if (wantsCheckoutJson(req)) {
    return NextResponse.json({ error: message }, { status });
  }
  const safe = escapeHtml(message);
  const html = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <meta name="robots" content="noindex" />
  <title>Não foi possível continuar · YAMI</title>
</head>
<body style="margin:0;background:#0b1220;color:#fff;font-family:Outfit,Segoe UI,sans-serif">
  <main style="max-width:36rem;margin:0 auto;padding:3rem 1.25rem">
    <p style="letter-spacing:.12em;text-transform:uppercase;color:#8b97b0;font-size:.7rem">Checkout</p>
    <h1 style="font-size:1.8rem;margin:.75rem 0">Não foi possível continuar</h1>
    <p style="line-height:1.5;color:#dcdcdc">${safe}</p>
    <p style="margin-top:1.5rem"><a href="/checkout" style="color:#67e8f9">Voltar ao checkout</a></p>
  </main>
</body>
</html>`;
  return new NextResponse(html, {
    status,
    headers: { "content-type": "text/html; charset=utf-8", "x-robots-tag": "noindex" },
  });
}
