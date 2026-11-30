"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { isCurrentNav, type NavItem } from "@/lib/site-nav";

export function SiteNav({ links, account }: { links: NavItem[]; account: NavItem }) {
  const pathname = usePathname() ?? "/";
  const items = [...links, account];
  return (
    <nav className="desktop-nav hidden items-center gap-4 text-[0.92rem] text-muted min-[1100px]:flex" aria-label="Principal">
      {items.map((link) => {
        const current = isCurrentNav(pathname, link.href);
        return (
          <Link
            key={link.href}
            href={link.href}
            className={current ? "nav-current" : "hover:text-ink"}
            aria-current={current ? "page" : undefined}
          >
            {link.label}
          </Link>
        );
      })}
    </nav>
  );
}
