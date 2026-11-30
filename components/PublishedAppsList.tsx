import type { CatalogApp } from "@/lib/store-apps";

function badgeLabel(badge: CatalogApp["badge"]): string {
  if (badge === "novo") return "novo";
  if (badge === "nao_verificado") return "não verificado";
  return "verificado";
}

export function PublishedAppsList({
  apps,
  heading = "Loja",
}: {
  apps: CatalogApp[];
  heading?: string | null;
}) {
  return (
    <section className={heading ? "mt-12" : "mt-8"}>
      {heading ? <h2 className="text-2xl font-semibold">{heading}</h2> : null}
      <p className={heading ? "mt-2 text-sm text-muted" : "text-sm text-muted"}>
        Apps públicos para quem tem conta. No Windows o download é externo. No Linux a instalação acontece no YAMI OS, que confere o SHA-256 antes de instalar.
      </p>
      {apps.length === 0 ? (
        <p className="mt-4 text-sm text-muted">Nenhum aplicativo público ainda.</p>
      ) : (
        <ul className="mt-4 space-y-3">
          {apps.map((app) => (
            <li key={app.id} className="card flex flex-wrap items-center justify-between gap-3 p-4 text-sm">
              <div className="min-w-0">
                <p className="font-medium">{app.name}</p>
                <p className="text-xs text-muted">
                  {app.publisher.name} · {badgeLabel(app.badge)} · {app.category} · {app.version} · {app.platform}
                </p>
                {app.description ? (
                  <p className="mt-1 line-clamp-3 text-sm text-ink-soft">{app.description}</p>
                ) : null}
              </div>
              {app.platform === "windows" && app.downloadUrl ? (
                <a className="btn-primary" href={app.downloadUrl} target="_blank" rel="noopener noreferrer">
                  {app.actionLabel}
                </a>
              ) : (
                <span className="text-xs text-muted">{app.actionLabel} no YAMI OS</span>
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
