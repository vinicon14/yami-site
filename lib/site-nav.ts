export type NavItem = { href: string; label: string };

/** Itens principais do menu. Requisitos e o texto “o que é” ficam no rodapé e na home. */
export const PRIMARY_NAV: NavItem[] = [
  { href: "/instalar-yami-os", label: "Instalar" },
  { href: "/loja", label: "Loja" },
  { href: "/precos", label: "Preços" },
  { href: "/painel", label: "Painel" },
  { href: "/faq", label: "Perguntas" },
];

export function accountNavItem(loggedIn: boolean): NavItem {
  return loggedIn
    ? { href: "/conta", label: "Minha conta" }
    : { href: "/entrar", label: "Entrar" };
}

export function isCurrentNav(pathname: string, href: string): boolean {
  if (href === "/") return pathname === "/";
  return pathname === href || pathname.startsWith(`${href}/`);
}
