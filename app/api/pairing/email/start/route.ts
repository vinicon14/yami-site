import { NextResponse } from "next/server";
import { emailEnabled } from "@/lib/config";
import { getStore } from "@/lib/db";
import { startPairingByEmail } from "@/lib/pairing";
import { sendPairingEmail } from "@/lib/email";
import { getSessionUser, readSessionCookie } from "@/lib/auth";
import { clientIp, isValidEmail, jsonError } from "@/lib/http";
import { rateLimit } from "@/lib/rate-limit";

export const dynamic = "force-dynamic";
export const runtime = "nodejs";

export async function POST(req: Request) {
  let body: Record<string, unknown> = {};
  try { body = await req.json(); } catch { body = {}; }
  const current = await getSessionUser(readSessionCookie(req));
  const email = String(body.email ?? current?.user.email ?? "").trim().toLowerCase();
  const deviceName = String(body.deviceName ?? "PC de casa");
  if (!isValidEmail(email)) return jsonError("Informe um e-mail válido.", 400);

  const limitedIp = rateLimit(`pair-email-ip:${clientIp(req)}`, 10, 15 * 60 * 1000);
  const limitedEmail = rateLimit(`pair-email:${email}`, 3, 60 * 60 * 1000);
  if (!limitedIp.ok || !limitedEmail.ok) {
    return jsonError("Muitas tentativas. Espere um pouco e tente de novo.", 429);
  }

  const store = await getStore();
  const hiddenDelivery = emailEnabled() ? "sent" : "unavailable";
  try {
    const started = await startPairingByEmail(store, email, deviceName);
    const sent = await sendPairingEmail(started.email, started.confirmToken);
    return NextResponse.json({
      ok: true,
      pollToken: started.pollToken,
      expiresAt: started.expiresAt,
      emailDelivery: sent.sent ? "sent" : "unavailable",
    });
  } catch {
    // Resposta genérica para não revelar quais contas têm licença.
    return NextResponse.json({
      ok: true,
      pollToken: crypto.randomUUID(),
      expiresAt: new Date(Date.now() + 10 * 60 * 1000).toISOString(),
      emailDelivery: hiddenDelivery,
    });
  }
}
