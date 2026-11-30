import Link from "next/link";

export function PainelEmBreve({ email }: { email: string }) {
  return (
    <article className="mx-auto flex min-h-full max-w-xl flex-col justify-center px-6 py-16">
      <p className="kicker">Painel remoto</p>
      <h1 className="mt-3 text-3xl font-semibold tracking-tight">
        Painel remoto indisponível
      </h1>
      <p className="mt-4 text-sm leading-relaxed text-muted">
        O painel remoto ainda não está ligado neste ambiente. Sua conta {email} continua
        valendo para a licença, o download e o pareamento quando o painel voltar.
      </p>
      <p className="mt-4 text-sm leading-relaxed text-muted">
        Nada do que você já pagou se perde. Tente de novo mais tarde ou volte para a conta.
      </p>
      <p className="mt-8 flex flex-wrap gap-3 text-sm">
        <Link href="/conta" className="btn-ghost">
          Ir para a conta
        </Link>
        <Link href="/" className="inline-flex px-4 py-2 text-muted underline underline-offset-2">
          Voltar ao início
        </Link>
      </p>
    </article>
  );
}
