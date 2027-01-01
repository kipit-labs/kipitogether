import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Route as RouteIcon } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { ConfirmDialog } from "@kipit-labs/kipitidy/confirm-dialog";

import { usePlan } from "@/features/trips/useTrip";
import { api } from "@/lib/api";

import { dayOf, useMyWalks, useWalks } from "./walks";

/** The hikes of a day of the album: those to see its photos on, and the person's own to show. */
export function DayWalks({ date }: { date: string }) {
  const { t } = useTranslation();
  const { id, base, timeZone } = usePlan();
  const queries = useQueryClient();
  const shown = (useWalks().data ?? []).filter((w) => dayOf(w, timeZone) === date);
  const mine = (useMyWalks().data ?? []).filter((w) => dayOf(w, timeZone) === date && !shown.some((s) => s.id === w.id));
  const show = useMutation({ mutationFn: (walk: string) => api.showWalk(id, walk), onSuccess: () => queries.invalidateQueries({ queryKey: ["walks", id] }) });
  return (
    <>
      {shown.map((w) => (
        <Button key={w.id} asChild variant="outline" size="sm">
          <Link to={`${base}/photos/hike/${w.id}`} aria-label={t("walks.seeOn", { name: w.name })}>
            <RouteIcon data-icon="inline-start" aria-hidden />
            {t("walks.see")}
          </Link>
        </Button>
      ))}
      {mine.map((w) => (
        <ConfirmDialog
          key={w.id}
          trigger={
            <Button variant="outline" size="sm" loading={show.isPending} aria-label={t("walks.showOne", { name: w.name })}>
              <RouteIcon data-icon="inline-start" aria-hidden />
              {t("walks.show")}
            </Button>
          }
          title={t("walks.showTitle", { name: w.name })}
          description={t("walks.showHint")}
          confirmLabel={t("walks.showIt")}
          cancelLabel={t("common.cancel")}
          onConfirm={() => show.mutate(w.id)}
        />
      ))}
    </>
  );
}
