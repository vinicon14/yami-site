/** Caminho estável do botão. A URL do arquivo fica só no servidor. */
export const OS_INSTALLER_PATH = "/api/yamios/instalador";

/**
 * Destino de `YAMIOS_INSTALADOR_URL`. Só https, sem usuário e senha na URL.
 * Vazio ou inválido vira null: a rota responde 200 em vez de redirecionar.
 */
export function configuredInstallerTarget(raw: string | undefined): string | null {
  if (typeof raw !== "string") return null;
  const value = raw.trim();
  if (!value || /[\r\n]/.test(value)) return null;
  try {
    const parsed = new URL(value);
    if (parsed.protocol !== "https:" || parsed.username || parsed.password || !parsed.hostname) return null;
    return parsed.toString();
  } catch {
    return null;
  }
}
