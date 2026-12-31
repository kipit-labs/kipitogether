import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import { Navigate, Outlet, useParams } from "react-router";
import { toast } from "sonner";
import { Loading } from "@kipit-labs/kipitidy/loading";
import { PageBody } from "@kipit-labs/kipitidy/top-bar";

import { ApiError } from "@/lib/api";
import { errorMessage } from "@/lib/errors";

import { contextOf, rememberTrip, useTripPlan } from "./useTrip";

/** Reads a trip for the pages under it, which have it whole from usePlan. */
export function TripPage() {
  const { t } = useTranslation();
  const { trip = "" } = useParams();
  const q = useTripPlan(trip);
  const gone = q.error instanceof ApiError && q.error.status === 404;
  useEffect(() => {
    if (gone) toast.error(t("trips.gone"));
    else rememberTrip(trip);
  }, [gone, t, trip]);
  if (gone) return <Navigate to="/" replace />;
  if (q.data) return <Outlet context={contextOf(q.data)} />;
  return q.isError ? (
    <PageBody>
      <p role="alert">{errorMessage(q.error)}</p>
    </PageBody>
  ) : (
    <Loading className="py-24" />
  );
}
