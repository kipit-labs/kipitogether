import { Luggage, Plus } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Badge } from "@kipit-labs/kipitidy/badge";
import { Button } from "@kipit-labs/kipitidy/button";
import { EmptyState } from "@kipit-labs/kipitidy/empty-state";
import { InstallCard } from "@kipit-labs/kipitidy/install-card";
import { Loading } from "@kipit-labs/kipitidy/loading";
import { PageBody } from "@kipit-labs/kipitidy/top-bar";

import { TopBar } from "@/features/layout/TopBar";
import type { Trip } from "@/lib/api";
import { phase } from "@/lib/dates";
import { errorMessage } from "@/lib/errors";
import { useDates, useNow } from "@/lib/useDates";

import { NewTrip } from "./NewTrip";
import { tripLink } from "./names";
import { useTrips } from "./useTrip";

/** The person's trips: those to come, then the past and archived ones. */
export function Trips() {
  const { t } = useTranslation();
  const trips = useTrips();
  const { date } = useNow("");
  const [adding, setAdding] = useState(false);
  const past = (trip: Trip) => !!trip.archivedAt || phase(trip, date)?.is === "after";
  const add = (
    <Button onClick={() => setAdding(true)}>
      <Plus data-icon="inline-start" aria-hidden />
      {t("trips.new")}
    </Button>
  );
  return (
    <>
      <TopBar crumbs={[{ label: t("trips.title") }]} actions={!!trips.data?.length && add} />
      <PageBody className="max-w-4xl">
        <InstallCard
          title={t("install.title")}
          description={t("install.description")}
          iosDescription={t("install.ios")}
          installLabel={t("install.install")}
          failedLabel={t("errors.generic")}
          dismissLabel={t("install.dismiss")}
        />
        {trips.isPending ? (
          <Loading />
        ) : trips.isError ? (
          <p role="alert">{errorMessage(trips.error)}</p>
        ) : trips.data.length === 0 ? (
          <EmptyState icon={Luggage} title={t("trips.empty")} description={t("trips.emptyHint")} action={add} />
        ) : (
          <>
            <TripList label={t("trips.coming")} trips={trips.data.filter((x) => !past(x))} today={date} />
            <TripList label={t("trips.past")} trips={trips.data.filter(past)} today={date} />
          </>
        )}
      </PageBody>
      {adding && <NewTrip onClose={() => setAdding(false)} />}
    </>
  );
}

function TripList({ label, trips, today }: { label: string; trips: Trip[]; today: string }) {
  const { t } = useTranslation();
  const { range, when } = useDates();
  if (trips.length === 0) return null;
  return (
    <section className="space-y-3">
      <h2 className="text-sm font-medium text-muted-foreground">{label}</h2>
      <ul className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        {trips.map((trip) => (
          <li key={trip.id}>
            <Link
              to={tripLink(trip, today)}
              className="flex h-full items-start justify-between gap-3 rounded-xl border bg-card p-4 outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
            >
              <span className="min-w-0">
                <span className="block truncate font-medium">{trip.name}</span>
                {trip.starts && <span className="block text-sm text-muted-foreground">{range(trip)}</span>}
              </span>
              <Badge className="shrink-0" variant={phase(trip, today)?.is === "during" ? "default" : "secondary"}>{trip.archivedAt ? t("trips.archived") : when(trip, today)}</Badge>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}
