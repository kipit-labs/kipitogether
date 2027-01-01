import { useSignOut } from "@kipit-labs/accounts";
import { CalendarDays, Images, LayoutDashboard, ListChecks, LogOut, Luggage, ScrollText, Settings, ShieldCheck, Sun, UserPlus, UserRound, Users, type LucideIcon } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, Outlet, ScrollRestoration, useLocation } from "react-router";
import { toast } from "sonner";
import { AppShell } from "@kipit-labs/kipitidy/app-shell";
import { DropdownMenuItem, DropdownMenuSeparator } from "@kipit-labs/kipitidy/dropdown-menu";
import { usePageFocus } from "@kipit-labs/kipitidy/page-focus";
import { usePageTitle } from "@kipit-labs/kipitidy/page-title";
import { useSidebar } from "@kipit-labs/kipitidy/sidebar";
import { SidebarBrand } from "@kipit-labs/kipitidy/sidebar-brand";
import { SidebarUser } from "@kipit-labs/kipitidy/sidebar-user";

import { DemoBanner } from "@/demo/DemoBanner";
import { useRequests } from "@/features/friends/requests";
import { SocialProvider } from "@/features/friends/SocialProvider";
import { usePhotos } from "@/features/photos/usePhotos";
import { NewTrip } from "@/features/trips/NewTrip";
import { Switcher } from "@/features/trips/Switcher";
import { useCurrentTrip } from "@/features/trips/useTrip";
import { ApiError, isAdmin, pictureOf } from "@/lib/api";
import { useFriendsOn, useMe } from "@/lib/auth";
import { errorMessage } from "@/lib/errors";
import { useKeptSince } from "@/lib/kept";
import { useOnline } from "@/lib/online";

/** A nav entry, current on its page and active on the pages under it too; `tab: false` ones are under More on phones. */
type Item = { href: string; icon: LucideIcon; label: string; under?: string; tab?: boolean };

/** The nav: the pages of the trip the app is about, the friends, then the admin's, folding under its label. */
const navOf = (trip: string | undefined, photos: boolean, friends: boolean, admin: boolean): { label?: string; items: Item[] }[] => [
  {
    items: trip
      ? [
          { href: `${trip}/today`, icon: Sun, label: "nav.today" },
          { href: trip, icon: LayoutDashboard, label: "nav.overview", under: `${trip}/polls/` },
          { href: `${trip}/plan`, icon: CalendarDays, label: "nav.plan" },
          { href: `${trip}/to-dos`, icon: ListChecks, label: "nav.todos", under: `${trip}/to-dos/`, tab: !photos }, // four tabs fit, and the overview has the to-dos
          ...(photos ? [{ href: `${trip}/photos`, icon: Images, label: "nav.photos", under: `${trip}/photos/` }] : []),
          { href: `${trip}/members`, icon: Users, label: "nav.members", tab: false },
          { href: `${trip}/settings`, icon: Settings, label: "nav.settings", tab: false },
        ]
      : [{ href: "/", icon: Luggage, label: "nav.trips" }],
  },
  ...(friends ? [{ items: [{ href: "/friends", icon: UserPlus, label: "nav.friends", under: "/friends/", tab: false }] }] : []),
  ...(admin
    ? [
        {
          label: "nav.admin",
          items: [
            { href: "/admin", icon: ShieldCheck, label: "nav.people", tab: false },
            { href: "/admin/audit", icon: ScrollText, label: "nav.audit", tab: false },
          ],
        },
      ]
    : []),
];

/** The signed-in app: an icon rail from md, a full sidebar from lg, a bottom tab bar on phones. */
export function Layout() {
  const { t } = useTranslation();
  const path = useLocation().pathname;
  const me = useMe();
  const friendsOn = useFriendsOn();
  const requests = useRequests();
  const trip = useCurrentTrip();
  const photos = usePhotos(trip?.id);
  const [adding, setAdding] = useState(false);
  const groups = navOf(trip && `/trips/${trip.id}`, !!photos.data || photos.error instanceof ApiError, friendsOn, isAdmin(me));
  const item = groups.flatMap((g) => g.items).find((i) => path === i.href || (i.under && path.startsWith(i.under)));
  // The account is under the person's name, and the list of trips behind the switcher.
  const title = path === "/settings" ? "nav.account" : path === "/" ? "nav.trips" : item?.label;
  usePageTitle(title && t(title));
  usePageFocus(path);
  return (
    <AppShell
      nav={groups.map((g) => ({
        ...(g.label && { label: t(g.label), fold: true }),
        items: g.items.map((i) => ({
          href: i.href, icon: i.icon, label: t(i.label), current: path === i.href, active: i === item,
          tab: i.tab,
          ...(i.href === "/friends" && requests > 0 && { badge: requests, badgeLabel: t("friends.requests", { count: requests }) }),
        })),
      }))}
      moreLabel={t("nav.more")}
      navLabel={t("nav.main")}
      skipLabel={t("nav.skip")}
      collapse="md"
      // Link, not NavLink: the shell sets aria-current itself, from `current` and `active`.
      renderLink={(item, children) => <Link to={item.href}>{children}</Link>}
      header={
        <>
          <SidebarBrand
            logo={<img src="/icon.svg" alt="" className="rounded-[27%] dark:ring-1 dark:ring-white/25" />}
            name="kipitrip"
            version={__APP_VERSION__}
          />
          <Switcher onNew={() => setAdding(true)} />
        </>
      }
      footer={<UserMenu />}
    >
      {import.meta.env.MODE === "demo" && <DemoBanner />}
      <Offline />
      <div className="flex-1">
        <SocialProvider>
          <Outlet />
        </SocialProvider>
      </div>
      {/* A link opens its page at the top; back and forward, where it was left. */}
      <ScrollRestoration />
      {adding && <NewTrip onClose={() => setAdding(false)} />}
    </AppShell>
  );
}

/** Says when what is on screen may be out of date: no connection, or a server that doesn't answer. Always in the page, so
 * the change is read out. */
function Offline() {
  const { t, i18n } = useTranslation();
  const online = useOnline();
  const since = useKeptSince();
  const time = since && new Intl.DateTimeFormat(i18n.language, { dateStyle: "medium", timeStyle: "short" }).format(new Date(since));
  return (
    <p role="status" className="shrink-0 bg-muted text-center text-sm">
      {(since || !online) && <span className="block px-4 py-1.5">{time ? t("errors.offlineSince", { time }) : t("errors.offlineStale")}</span>}
    </p>
  );
}

/** Who is signed in, at the bottom of the sidebar: their account, and signing out. */
function UserMenu() {
  const { t } = useTranslation();
  const me = useMe();
  const { setOpenMobile } = useSidebar();
  const signOut = useSignOut((err) => toast.error(t("errors.generic"), { description: errorMessage(err) }));
  return (
    <SidebarUser person={me} src={pictureOf(me)} detail={me.email} label={t("nav.user", { name: me.name })}>
      <DropdownMenuItem asChild onSelect={() => setOpenMobile(false)}>
        <Link to="/settings">
          <UserRound aria-hidden />
          {t("nav.account")}
        </Link>
      </DropdownMenuItem>
      <DropdownMenuSeparator />
      <DropdownMenuItem variant="destructive" onSelect={() => signOut.mutate()}>
        <LogOut aria-hidden />
        {t("nav.signOut")}
      </DropdownMenuItem>
    </SidebarUser>
  );
}
