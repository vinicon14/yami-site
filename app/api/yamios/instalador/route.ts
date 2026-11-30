import { NextResponse } from "next/server";
import { configuredInstallerTarget } from "@/lib/yamios/installer-link";

export const dynamic = "force-dynamic";

const page = `<!doctype html>
<html lang="pt-BR">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Instalador do YAMI OS</title>
<body style="margin:0;background:#0b1220;color:#fff;font-family:Segoe UI,sans-serif">
<main style="max-width:36rem;margin:0 auto;padding:3rem 1.25rem">
<p style="letter-spacing:.12em;text-transform:uppercase;color:#8b97b0;font-size:.7rem">YAMI OS</p>
<h1 style="font-size:1.8rem">O instalador ainda não foi publicado</h1>
<p style="color:#dcdcdc;line-height:1.5">Quando o arquivo estiver no ar, este endereço leva ao .exe. Até lá, a ISO continua no guia como caminho avançado.</p>
<p><a href="/instalar-yami-os" style="color:#67e8f9">Voltar para instalar o YAMI OS</a></p>
</main>
</body>
</html>`;

export async function GET() {
  const target = configuredInstallerTarget(process.env.YAMIOS_INSTALADOR_URL);
  if (!target) {
    return new NextResponse(page, {
      status: 200,
      headers: {
        "content-type": "text/html; charset=utf-8",
        "cache-control": "no-store",
      },
    });
  }
  const response = NextResponse.redirect(target, 302);
  response.headers.set("cache-control", "no-store");
  return response;
}
