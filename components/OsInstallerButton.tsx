import { configuredInstallerTarget, OS_INSTALLER_PATH } from "@/lib/yamios/installer-link";

export function OsInstallerButton({ className = "btn-primary" }: { className?: string }) {
  const ready = configuredInstallerTarget(process.env.YAMIOS_INSTALADOR_URL) != null;
  return (
    <>
      <a className={className} href={OS_INSTALLER_PATH}>
        Baixar instalador
      </a>
      {ready ? null : (
        <span className="w-full text-xs leading-relaxed text-muted">
          O arquivo do instalador ainda não foi publicado. O botão abre um aviso, sem página inexistente.
        </span>
      )}
    </>
  );
}
