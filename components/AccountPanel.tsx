"use client";

import { CopyButton } from "./CopyButton";
import { LicenseRequired } from "./LicenseRequired";
import { auditActionLabel, explainUserError, orderStatusLabel } from "@/lib/user-messages";
import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import Link from "next/link";

type License = { id: string; key: string; orderId: string; createdAt: string };
type Order = {
  id: string;
  status: string;
  amountBrl: number;
  paidAt: string | null;
  createdAt: string;
};
type Device = {
  id: string;
  name: string;
  createdAt: string;
  lastSeenAt: string | null;
  revoked: boolean;
};
type Audit = { id: string; action: string; createdAt: string; meta: string | null };

export function pairingButtonText(hasPending: boolean): string {
  return hasPending ? "Reenviar link" : "Enviar link de ativação";
}

export function AccountPanel({
  name,
  licenses,
  orders,
  devices,
  audit,
}: {
  name?: string | null;
  licenses: License[];
  orders: Order[];
  devices: Device[];
  audit: Audit[];
}) {
  const router = useRouter();
  const [msg, setMsg] = useState<string | null>(null);
  const [downloadToken, setDownloadToken] = useState<string | null>(null);
  const [downloadExpires, setDownloadExpires] = useState<string | null>(null);
  const [apkReady, setApkReady] = useState(true);
  const [deviceName, setDeviceName] = useState("PC de casa");
  const [pairCode, setPairCode] = useState("");
  const [hasPendingPairing, setHasPendingPairing] = useState(false);
  const [accountName, setAccountName] = useState(name ?? "");
  const [accountPassword, setAccountPassword] = useState("");
  const [busy, setBusy] = useState<string | null>(null);

  async function logout() {
    setBusy("logout");
    await fetch("/api/auth/logout", { method: "POST" });
    router.push("/");
    router.refresh();
  }

  async function newLink(orderId: string) {
    setMsg(null);
    setBusy("download");
    const res = await fetch("/api/auth/download-link", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ orderId }),
    });
    const data = (await res.json()) as {
      error?: string;
      token?: string;
      expiresAt?: string;
      apkComingSoon?: boolean;
    };
    setBusy(null);
    if (!res.ok) {
      setMsg(explainUserError(data.error, "Não foi possível emitir o link."));
      return;
    }
    setDownloadToken(data.token ?? null);
    setDownloadExpires(data.expiresAt ?? null);
    setApkReady(!data.apkComingSoon);
    setMsg("Links emitidos. Valem 24 horas e têm um limite de usos.");
  }

  async function sendPairingLink() {
    setMsg(null);
    setBusy("pair-email");
    const res = await fetch("/api/pairing/email/start", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email: "", deviceName }),
    });
    const data = (await res.json()) as { error?: string; emailDelivery?: string };
    setBusy(null);
    if (!res.ok) {
      setMsg(explainUserError(data.error, "Não foi possível enviar o link."));
      return;
    }
    setHasPendingPairing(true);
    setMsg(
      data.emailDelivery === "unavailable"
        ? "Não deu para enviar o e-mail agora. Ative o computador com o código de 6 caracteres do aplicativo."
        : "Se esta conta tiver licença, o link foi enviado para o e-mail. Ele expira em cerca de 10 minutos.",
    );
  }

  async function confirmCode(event: FormEvent) {
    event.preventDefault();
    setMsg(null);
    setBusy("pair-code");
    const res = await fetch("/api/pairing/confirm", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ code: pairCode, deviceName }),
    });
    const data = (await res.json().catch(() => ({}))) as { error?: string };
    setBusy(null);
    if (!res.ok) {
      setMsg(explainUserError(data.error, "Não foi possível parear."));
      return;
    }
    setPairCode("");
    setMsg("Computador pareado. Ele aparece na lista abaixo.");
    router.refresh();
  }

  async function saveAccount(event: React.FormEvent) {
    event.preventDefault();
    setMsg(null);
    setBusy("save");
    if (typeof navigator !== "undefined" && !navigator.onLine) {
      const passwordWasEntered = Boolean(accountPassword);
      window.dispatchEvent(new CustomEvent("yami:queue-account-name", {
        detail: { name: accountName },
      }));
      setAccountPassword("");
      setBusy(null);
      setMsg(passwordWasEntered
        ? "Nome salvo neste dispositivo e será sincronizado quando a internet voltar. A senha não foi alterada; tente novamente quando estiver online."
        : "Nome salvo neste dispositivo. Será sincronizado automaticamente quando a internet voltar.");
      return;
    }
    const res = await fetch("/api/conta", {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name: accountName, password: accountPassword }),
    });
    const data = (await res.json()) as { error?: string };
    setBusy(null);
    if (!res.ok) {
      setMsg(explainUserError(data.error, "Não foi possível salvar."));
      return;
    }
    setAccountPassword("");
    setMsg("Dados da conta atualizados.");
    router.refresh();
  }

  async function revoke(deviceId: string) {
    setMsg(null);
    setBusy(`revoke:${deviceId}`);
    const res = await fetch("/api/pairing/revoke", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ deviceId }),
    });
    const data = (await res.json()) as { error?: string };
    setBusy(null);
    if (!res.ok) {
      setMsg(explainUserError(data.error, "Não foi possível desconectar."));
      return;
    }
    router.refresh();
  }

  return (
    <div className="mt-10 space-y-12">
      {msg && (
        <p className="card px-4 py-3 text-sm" role="status">
          {msg}
        </p>
      )}

      <section>
        <h2 className="text-2xl font-semibold">Dados da conta</h2>
        <form onSubmit={(e) => void saveAccount(e)} className="card mt-4 space-y-3 p-4">
          <label className="block text-xs text-muted">
            Nome
            <input
              className="field mt-1 w-full"
              value={accountName}
              onChange={(e) => setAccountName(e.target.value)}
              maxLength={80}
              placeholder="Seu nome"
            />
          </label>
          <label className="block text-xs text-muted">
            Nova senha <span className="font-normal">(deixe em branco para manter)</span>
            <input
              className="field mt-1 w-full"
              type="password"
              value={accountPassword}
              onChange={(e) => setAccountPassword(e.target.value)}
              minLength={8}
              maxLength={128}
              autoComplete="new-password"
            />
          </label>
          <button className="btn-primary" type="submit" disabled={busy === "save"} aria-busy={busy === "save"}>
            {busy === "save" ? "Salvando…" : "Salvar dados"}
          </button>
        </form>
      </section>

      <section>
        <h2 className="text-2xl font-semibold">Licenças</h2>
        {licenses.length === 0 ? (
          <div className="mt-4">
            <LicenseRequired />
          </div>
        ) : (
          <ul className="mt-4 space-y-4">
            {licenses.map((l) => (
              <li key={l.id} className="card p-4">
                <div className="flex flex-wrap items-center gap-3">
                  <code className="font-mono text-sm tracking-wide">{l.key}</code>
                  <CopyButton value={l.key} />
                </div>
                <button
                  type="button"
                  onClick={() => newLink(l.orderId)}
                  className="btn-ghost mt-3 px-3 py-1.5"
                  disabled={busy === "download"}
                  aria-busy={busy === "download"}
                >
                  {busy === "download" ? "Emitindo link…" : "Emitir link de download"}
                </button>
              </li>
            ))}
          </ul>
        )}
        {downloadToken && (
          <ul className="mt-4 space-y-2 text-sm">
            <li>
              <a
                href={`/api/download?token=${downloadToken}&file=setup`}
                className="text-accent-text underline underline-offset-2 hover:text-accent-hover"
              >
                Baixar instalador Windows
              </a>
            </li>
            <li>
              <a
                href={`/api/download?token=${downloadToken}&file=portable`}
                className="text-accent-text underline underline-offset-2 hover:text-accent-hover"
              >
                Baixar Windows portátil
              </a>
            </li>
            <li>
              {apkReady ? (
                <a
                  href={`/api/download?token=${downloadToken}&file=apk`}
                  className="text-accent-text underline underline-offset-2 hover:text-accent-hover"
                >
                  Baixar aplicativo Android (APK)
                </a>
              ) : (
                <span className="text-muted">APK em breve</span>
              )}
            </li>
            {downloadExpires ? (
              <li className="text-xs text-muted">
                Expira em{" "}
                {new Date(downloadExpires).toLocaleString("pt-BR", {
                  timeZone: "America/Sao_Paulo",
                })}{" "}
                (horário de Brasília).
              </li>
            ) : null}
          </ul>
        )}
      </section>

      <section>
        <h2 className="text-2xl font-semibold">Pedidos</h2>
        {orders.length === 0 ? (
          <p className="mt-3 text-sm text-muted">Nenhum pedido neste e-mail.</p>
        ) : (
          <ul className="mt-4 space-y-2 text-sm">
            {orders.map((o) => (
              <li key={o.id} className="flex flex-wrap justify-between gap-2 border-b border-line py-2">
                <span className="font-mono text-xs text-muted">{o.id.slice(0, 8)}</span>
                <span>{orderStatusLabel(o.status)}</span>
                <span>
                  {new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" }).format(o.amountBrl)}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>

      <section>
        <h2 className="text-2xl font-semibold">Computadores pareados</h2>
        <p className="mt-2 text-sm text-muted">
          No aplicativo da YAMI, peça um código de 6 caracteres e digite abaixo.
          Se preferir, enviamos um link de ativação para o e-mail desta conta.
        </p>
        <form onSubmit={(e) => void confirmCode(e)} className="mt-4 flex flex-wrap items-end gap-3">
          <div>
            <label htmlFor="deviceName" className="block text-xs text-muted">
              Nome do PC
            </label>
            <input
              id="deviceName"
              value={deviceName}
              onChange={(e) => setDeviceName(e.target.value)}
              className="field mt-1 w-44"
            />
          </div>
          <div>
            <label htmlFor="pairCode" className="block text-xs text-muted">
              Código do aplicativo
            </label>
            <input
              id="pairCode"
              value={pairCode}
              onChange={(e) => setPairCode(e.target.value.toUpperCase())}
              className="field mt-1 w-36 font-mono tracking-widest"
              maxLength={8}
              autoComplete="one-time-code"
              inputMode="text"
              required
            />
          </div>
          <button type="submit" className="btn-primary" disabled={busy === "pair-code"} aria-busy={busy === "pair-code"}>
            {busy === "pair-code" ? "Pareando…" : "Ativar com código"}
          </button>
        </form>
        <div className="mt-4">
          <button
            type="button"
            onClick={() => void sendPairingLink()}
            className="btn-ghost"
            disabled={busy === "pair-email"}
            aria-busy={busy === "pair-email"}
          >
            {busy === "pair-email" ? "Enviando…" : pairingButtonText(hasPendingPairing)}
          </button>
        </div>
        <ul className="mt-6 space-y-3">
          {devices.map((d) => (
            <li key={d.id} className="card flex flex-wrap items-center justify-between gap-3 p-3 text-sm">
              <div>
                <p className="font-medium">{d.name}</p>
                <p className="text-xs text-muted">
                  {d.revoked ? "desconectado" : "ativo"}
                  {d.lastSeenAt
                    ? ` · visto ${new Date(d.lastSeenAt).toLocaleString("pt-BR", { timeZone: "America/Sao_Paulo" })}`
                    : ""}
                </p>
              </div>
              {!d.revoked && (
                <button
                  type="button"
                  onClick={() => revoke(d.id)}
                  className="btn-ghost px-3 py-1.5 text-xs"
                  disabled={busy === `revoke:${d.id}`}
                >
                  {busy === `revoke:${d.id}` ? "Desconectando…" : "Desconectar"}
                </button>
              )}
            </li>
          ))}
        </ul>
        <p className="mt-4 text-sm">
          <Link href="/painel" className="text-accent-text underline underline-offset-2 hover:text-accent-hover">
            Abrir o painel remoto
          </Link>
        </p>
      </section>

      <section>
        <h2 className="text-2xl font-semibold">Registro de acesso</h2>
        {audit.length === 0 ? (
          <p className="mt-3 text-sm text-muted">Nenhuma ação registrada ainda.</p>
        ) : (
          <ul className="mt-4 space-y-1 font-mono text-xs text-muted">
            {audit.map((a) => (
              <li key={a.id}>
                {new Date(a.createdAt).toLocaleString("pt-BR", { timeZone: "America/Sao_Paulo" })}{" "}
                — {auditActionLabel(a.action)}
                {a.meta ? ` (${a.meta})` : ""}
              </li>
            ))}
          </ul>
        )}
      </section>

      <button
        type="button"
        onClick={() => void logout()}
        className="btn-ghost"
        disabled={busy === "logout"}
        aria-busy={busy === "logout"}
      >
        {busy === "logout" ? "Saindo…" : "Sair"}
      </button>
    </div>
  );
}
