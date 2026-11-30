import Link from "next/link";
import { PublishedAppsList } from "@/components/PublishedAppsList";
import { getStore } from "@/lib/db";
import { catalogForShowcase } from "@/lib/store-apps";
import { getSiteUrl } from "@/lib/config";
import type { User } from "@/lib/db/types";
import type { Metadata } from "next";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Loja",
  description:
    "Aplicativos públicos da loja YAMI. No Windows o download é externo. No YAMI OS a instalação confere o SHA-256.",
};

const PUBLIC_VIEWER: User = {
  id: "publico",
  email: "publico@yami.local",
  name: null,
  passwordHash: "",
  createdAt: "1970-01-01T00:00:00.000Z",
};

export default async function LojaPage() {
  const store = await getStore();
  const apps = await catalogForShowcase(store, PUBLIC_VIEWER, { baseUrl: getSiteUrl() });

  return (
    <article className="mx-auto max-w-2xl px-5 py-12 md:px-8 md:py-16">
      <p className="kicker">Loja</p>
      <h1 className="mt-3 text-4xl font-semibold tracking-tight">Aplicativos</h1>
      <p className="mt-4 text-sm leading-relaxed text-muted">
        Aqui aparecem só os apps já aprovados para todo mundo. Um app novo fica primeiro
        só na conta de quem publicou e entra nesta lista depois da revisão.
      </p>
      <PublishedAppsList apps={apps} heading={null} />
      <p className="mt-8 text-sm">
        <Link href="/entrar?next=/conta" className="text-accent-text underline underline-offset-2 hover:text-accent-hover">
          Entre na sua conta para publicar um app
        </Link>
      </p>
    </article>
  );
}
