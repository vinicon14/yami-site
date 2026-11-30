import { cookies } from "next/headers";
import { getSessionUser, SESSION_COOKIE } from "@/lib/auth";
import { accountNavItem, PRIMARY_NAV } from "@/lib/site-nav";
import { BuyButton } from "./BuyButton";
import { MobileMenu } from "./MobileMenu";
import { SiteNav } from "./SiteNav";
import { YamiWordmark } from "./YamiWordmark";

export async function SiteHeader() {
  const jar = await cookies();
  const current = await getSessionUser(jar.get(SESSION_COOKIE)?.value);
  const account = accountNavItem(Boolean(current));

  return (
    <header className="site-header sticky top-0 z-40 border-b border-line/80 bg-canvas/80 backdrop-blur-md">
      <div className="mx-auto flex max-w-6xl items-center justify-between gap-3 px-4 py-2 md:px-8">
        <YamiWordmark />
        <div className="hidden items-center gap-3 min-[1100px]:flex">
          <SiteNav links={PRIMARY_NAV} account={account} />
          <BuyButton />
        </div>
        <MobileMenu links={PRIMARY_NAV} account={account}>
          <BuyButton full />
        </MobileMenu>
      </div>
    </header>
  );
}
