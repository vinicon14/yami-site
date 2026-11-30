import { afterEach, describe, expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import HomePage from "../app/(site)/page";
import InstalarYamiOsPage from "../app/(site)/instalar-yami-os/page";
import { GET } from "../app/api/yamios/instalador/route";
import { configuredInstallerTarget, OS_INSTALLER_PATH } from "../lib/yamios/installer-link";

const ENV = "YAMIOS_INSTALADOR_URL";

afterEach(() => {
  delete process.env[ENV];
});

describe("link do instalador do YAMI OS", () => {
  it("só aceita https sem usuário na URL", () => {
    expect(configuredInstallerTarget(undefined)).toBeNull();
    expect(configuredInstallerTarget("  ")).toBeNull();
    expect(configuredInstallerTarget("http://github.com/a.exe")).toBeNull();
    expect(configuredInstallerTarget("https://user:segredo@github.com/a.exe")).toBeNull();
    expect(configuredInstallerTarget("javascript:alert(1)")).toBeNull();
    expect(
      configuredInstallerTarget(
        "https://github.com/vinicon14/yamios-releases/releases/download/v2.0.1/YamiOS-Instalador.exe",
      ),
    ).toBe("https://github.com/vinicon14/yamios-releases/releases/download/v2.0.1/YamiOS-Instalador.exe");
  });

  it("responde 200 com aviso quando a URL não está configurada", async () => {
    delete process.env[ENV];
    const res = await GET();
    expect(res.status).toBe(200);
    expect(res.status).not.toBe(404);
    expect(await res.text()).toContain("ainda não foi publicado");
    expect(res.headers.get("content-type")).toContain("text/html");
  });

  it("redireciona para o asset quando a URL é https", async () => {
    const target = "https://github.com/vinicon14/yamios-releases/releases/download/v2.0.1/YamiOS-Instalador.exe";
    process.env[ENV] = `  ${target} `;
    const res = await GET();
    expect(res.status).toBe(302);
    expect(res.headers.get("location")).toBe(target);
    expect(res.headers.get("cache-control")).toBe("no-store");
  });

  it("ignora uma URL inválida sem responder 404", async () => {
    process.env[ENV] = "nota-url";
    const res = await GET();
    expect(res.status).toBe(200);
    expect(await res.text()).toContain("ainda não foi publicado");
  });

  it("coloca o botão na home e no guia, com a ISO como caminho avançado", () => {
    delete process.env[ENV];
    const home = renderToStaticMarkup(<HomePage />);
    expect(home).toContain("Baixar instalador");
    expect(home).toContain(`href="${OS_INSTALLER_PATH}"`);
    expect(home).toContain("Opção avançada: baixar a ISO");

    const guide = renderToStaticMarkup(<InstalarYamiOsPage />);
    expect(guide).toContain("Baixar instalador");
    expect(guide).toContain("O jeito fácil");
    expect(guide).toContain("Rufus");
    expect(guide).toContain("Baixar a parte 1");
    expect(guide).toContain("Pronto! Reinicie o computador e aperte F12");
  });
});
