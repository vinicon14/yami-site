import Link from "next/link";
import { BuyButton } from "@/components/BuyButton";
import { PRODUCT } from "@/lib/config";
import { YAMI_OS_NAME } from "@/lib/yamios/brand";
import type { Metadata } from "next";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Requisitos",
  description:
    "A YAMI roda em Windows 10 ou 11 de 64 bits. Veja o que você precisa para instalar e usar o painel remoto.",
};

export default function RequisitosPage() {
  return (
    <article className="mx-auto max-w-2xl px-5 py-12 md:px-8 md:py-16">
      <p className="kicker">Requisitos</p>
      <h1 className="mt-3 text-4xl font-semibold tracking-tight">O que você precisa</h1>
      <ul className="mt-8 list-disc space-y-3 pl-5 text-sm leading-relaxed">
        <li>
          <strong className="font-medium">Sistema:</strong> Windows 10 ou Windows 11, versão de
          64 bits (x64). O aplicativo pago da YAMI {PRODUCT.version} não instala em 32 bits,
          em ARM nem em macOS.
        </li>
        <li>
          <strong className="font-medium">Computador próprio:</strong> o aplicativo fica neste
          PC. É dele que sai o painel remoto e o Forage.
        </li>
        <li>
          <strong className="font-medium">Internet:</strong> necessária para o pagamento, o
          download, o pareamento do painel e, se você escolher, para APIs de modelo. Um modelo
          local pode funcionar sem rede, depois de baixado, conforme a configuração.
        </li>
        <li>
          <strong className="font-medium">Outro computador:</strong> qualquer um com navegador
          atual, só para o painel remoto — desde que o PC de casa esteja ligado, com a YAMI
          aberta e pareada.
        </li>
      </ul>
      <p className="mt-8 text-sm text-muted">
        Não informamos números de memória ou disco que não tenhamos medido. Se uma versão
        futura exigir algo a mais, isso entra nesta página.
      </p>
      <h2 className="mt-10 text-2xl font-semibold tracking-tight">YAMI OS e Android</h2>
      <p className="mt-3 text-sm leading-relaxed text-muted">
        O {YAMI_OS_NAME} é um sistema à parte e o download da ISO é gratuito. O passo a passo
        está em{" "}
        <Link href="/instalar-yami-os" className="text-accent-text underline underline-offset-2 hover:text-accent-hover">
          baixar e instalar
        </Link>
        . O APK Android, quando publicado, sai na{" "}
        <Link href="/conta" className="text-accent-text underline underline-offset-2 hover:text-accent-hover">
          sua conta
        </Link>{" "}
        junto com o instalador Windows, para quem tem licença.
      </p>
      <div className="mt-8">
        <BuyButton />
      </div>
    </article>
  );
}
