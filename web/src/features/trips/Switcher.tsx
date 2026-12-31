import { List, Map as MapIcon, Plus } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { DropdownMenuItem, DropdownMenuSeparator } from "@kipit-labs/kipitidy/dropdown-menu";
import { useSidebar } from "@kipit-labs/kipitidy/sidebar";
import { SidebarSwitcher } from "@kipit-labs/kipitidy/sidebar-switcher";

import { useNow } from "@/lib/useDates";

import { tripLink } from "./names";
import { useCurrentTrip, useTrips } from "./useTrip";

/** Which trip the nav is about, and the way to the others. onNew opens New trip, kept out of the phone's More sheet, which
 * goes as it opens. */
export function Switcher({ onNew }: { onNew: () => void }) {
  const { t } = useTranslation();
  const trips = useTrips();
  const current = useCurrentTrip();
  const { date } = useNow("");
  const { setOpenMobile } = useSidebar();
  const name = current?.name ?? t("trips.title");
  return (
    <SidebarSwitcher
      icon={MapIcon}
      name={name}
      label={t("trips.switch", { name })}
      // Someone may have added the person to a trip meanwhile: opened, it asks again.
      onOpenChange={(open) => open && void trips.refetch()}
    >
      {trips.data
        ?.filter((trip) => !trip.archivedAt)
        .map((trip) => (
          <DropdownMenuItem key={trip.id} asChild onSelect={() => setOpenMobile(false)}>
            <Link to={tripLink(trip, date)} aria-current={trip.id === current?.id ? "true" : undefined}>
              <MapIcon aria-hidden />
              <span className="min-w-0 flex-1 truncate">{trip.name}</span>
            </Link>
          </DropdownMenuItem>
        ))}
      <DropdownMenuSeparator />
      <DropdownMenuItem asChild onSelect={() => setOpenMobile(false)}>
        <Link to="/">
          <List aria-hidden />
          {t("trips.all")}
        </Link>
      </DropdownMenuItem>
      <DropdownMenuItem
        onSelect={() => {
          setOpenMobile(false);
          onNew();
        }}
      >
        <Plus aria-hidden />
        {t("trips.new")}
      </DropdownMenuItem>
    </SidebarSwitcher>
  );
}
