"use client";

import Link from "next/link";
import { useEffect, useId, useRef, useState } from "react";
import { usePathname } from "next/navigation";
import { isCurrentNav, type NavItem } from "@/lib/site-nav";

export function MobileMenu({
  links,
  account,
  children,
}: {
  links: NavItem[];
  account: NavItem;
  children: React.ReactNode;
}) {
  const pathname = usePathname();
  const [openPath, setOpenPath] = useState<string | null>(null);
  const open = openPath === pathname;
  const panelId = useId();
  const rootRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpenPath(null);
    };
    const onPointer = (event: PointerEvent) => {
      if (!rootRef.current?.contains(event.target as Node)) setOpenPath(null);
    };
    document.addEventListener("keydown", onKey);
    document.addEventListener("pointerdown", onPointer);
    return () => {
      document.removeEventListener("keydown", onKey);
      document.removeEventListener("pointerdown", onPointer);
    };
  }, [open]);

  return (
    <div ref={rootRef} className="relative min-[1100px]:hidden">
      <button
        type="button"
        className="menu-button"
        aria-expanded={open}
        aria-controls={panelId}
        aria-label={open ? "Fechar menu" : "Abrir menu"}
        onClick={() => setOpenPath(open ? null : pathname)}
      >
        <span className="menu-glyph" data-open={open ? "true" : "false"} aria-hidden="true">
          <span />
          <span />
          <span />
        </span>
        {open ? "Fechar" : "Menu"}
      </button>
      {open ? (
        <nav id={panelId} className="mobile-panel" aria-label="Menu">
          {[...links, account].map((link) => {
            const current = isCurrentNav(pathname, link.href);
            return (
              <Link
                key={link.href}
                href={link.href}
                aria-current={current ? "page" : undefined}
                className={current ? "nav-current" : undefined}
                onClick={() => setOpenPath(null)}
              >
                {link.label}
              </Link>
            );
          })}
          <div className="pt-1" onClick={() => setOpenPath(null)}>
            {children}
          </div>
        </nav>
      ) : null}
    </div>
  );
}
