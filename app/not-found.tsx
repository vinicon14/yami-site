import Link from "next/link";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";

export default function NotFound() {
  return (
    <>
      <a href="#conteudo" className="skip-link">
        Pular para o conteúdo
      </a>
      <SiteHeader />
      <main id="conteudo" className="site-main mx-auto flex w-full max-w-xl flex-1 flex-col px-5 py-16 md:px-8">
        <p className="kicker">404</p>
        <h1 className="mt-3 text-4xl font-semibold tracking-tight">Essa página não existe</h1>
        <p className="mt-4 text-sm leading-relaxed text-muted">
          O endereço pode ter mudado. Use um dos caminhos abaixo para continuar.
        </p>
        <ul className="mt-8 space-y-2 text-sm">
          <li>
            <Link href="/" className="text-accent-text underline underline-offset-2 hover:text-accent-hover">
              Página inicial
            </Link>
          </li>
          <li>
            <Link href="/instalar-yami-os" className="text-accent-text underline underline-offset-2 hover:text-accent-hover">
              Baixar e instalar
            </Link>
          </li>
          <li>
            <Link href="/loja" className="text-accent-text underline underline-offset-2 hover:text-accent-hover">
              Loja
            </Link>
          </li>
          <li>
            <Link href="/conta" className="text-accent-text underline underline-offset-2 hover:text-accent-hover">
              Minha conta
            </Link>
          </li>
        </ul>
      </main>
      <SiteFooter />
    </>
  );
}
