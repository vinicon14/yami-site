"use client";

import Link from "next/link";
import { Suspense } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";
import { explainUserError } from "@/lib/user-messages";
import { pairingLoginPath } from "@/lib/pairing-navigation";

export const dynamic = "force-dynamic";

function ParearContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const token = searchParams.get("token") ?? "";
  const [message, setMessage] = useState("");
  const [needsLogin, setNeedsLogin] = useState(false);
  const [busy, setBusy] = useState(false);

  async function confirm() {
    setBusy(true);
    setNeedsLogin(false);
    const res = await fetch("/api/pairing/confirm", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ token }),
    });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) {
      setNeedsLogin(res.status === 401);
      setMessage(explainUserError(data.error, "Não foi possível confirmar o pareamento."));
      setBusy(false);
      return;
    }
    setMessage("Computador ativado. Você já pode fechar esta página.");
    setBusy(false);
    router.refresh();
  }

  return (
    <main className="mx-auto max-w-xl px-5 py-12 md:px-8 md:py-16">
      <p className="kicker">Pareamento</p>
      <h1 className="mt-3 text-4xl font-semibold tracking-tight">Ativar computador</h1>
      {token ? (
        <p className="mt-4 text-sm leading-relaxed text-muted">
          Clique no botão abaixo para confirmar o pareamento deste computador com sua conta YAMI.
        </p>
      ) : (
        <p className="mt-4 text-sm leading-relaxed text-muted" role="status">
          Este endereço não traz o código do link. Abra o link completo do e-mail ou ative o
          computador em Minha conta com o código de 6 caracteres do aplicativo.
        </p>
      )}
      <button
        className="btn-primary mt-6"
        disabled={busy || !token}
        aria-busy={busy}
        onClick={() => void confirm()}
      >
        {busy ? "Confirmando…" : "Confirmar pareamento"}
      </button>
      {!token ? (
        <p className="mt-3 text-xs text-muted">
          O botão só fica disponível quando o link traz o código de confirmação.
        </p>
      ) : null}
      {message ? <p className="mt-4 text-sm" role="alert">{message}</p> : null}
      {needsLogin && token ? (
        <p className="mt-3 text-sm">
          <Link href={pairingLoginPath(token)} className="text-accent-text underline underline-offset-2 hover:text-accent-hover">
            Entrar para confirmar
          </Link>
        </p>
      ) : null}
      <p className="mt-8 text-sm">
        <Link href="/conta" className="text-accent-text underline underline-offset-2 hover:text-accent-hover">
          Ir para minha conta
        </Link>
      </p>
    </main>
  );
}

export default function ParearPage() {
  return (
    <Suspense fallback={<main className="mx-auto max-w-xl px-5 py-12">Carregando…</main>}>
      <ParearContent />
    </Suspense>
  );
}
