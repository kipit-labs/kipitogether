import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ChevronLeft, ChevronRight, EyeOff } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Link, Navigate, useNavigate, useParams, useSearchParams } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { ConfirmDialog } from "@kipit-labs/kipitidy/confirm-dialog";
import { Loading } from "@kipit-labs/kipitidy/loading";
import { PageBody } from "@kipit-labs/kipitidy/top-bar";

import { TrackMap } from "@/features/hikes/Route";
import { useHikeFacts } from "@/features/hikes/useHikes";
import { TopBar } from "@/features/layout/TopBar";
import { nameOf } from "@/features/trips/names";
import { Face } from "@/features/trips/parts";
import { usePlan } from "@/features/trips/useTrip";
import { ApiError, api, type Photo, type Walk } from "@/lib/api";
import { useMe } from "@/lib/auth";
import { errorMessage } from "@/lib/errors";
import { useDates } from "@/lib/useDates";

import { addedBy, lasts } from "./album";
import { PlayMark } from "./PlayMark";
import { Small } from "./Small";
import { useCount } from "./useCount";
import { usePhotos } from "./usePhotos";
import { useWhen } from "./useWhen";
import { Viewer } from "./Viewer";
import { dayOf, placed, useWalk } from "./walks";

/** A hike someone walked, with the trip's photos and videos where they were taken. */
export function HikePage() {
  const { t } = useTranslation();
  const { walk = "" } = useParams();
  const { id, base, name } = usePlan();
  const hike = useWalk(walk);
  const photos = usePhotos(id);
  if (hike.error instanceof ApiError && hike.error.status === 404) return <Navigate to={`${base}/photos`} replace />; // no longer shown
  return (
    <>
      <TopBar crumbs={[{ label: name, link: <Link to={base} /> }, { label: t("nav.photos"), link: <Link to={`${base}/photos`} /> }, { label: hike.data?.name ?? t("hikes.hike") }]} />
      <PageBody>
        {hike.data && !photos.isPending ? (
          <OnTheHike walk={hike.data} photos={photos.data?.photos ?? []} canLike={!!photos.data?.canLike} />
        ) : hike.error ? (
          <p role="alert">{errorMessage(hike.error)}</p>
        ) : (
          <Loading className="py-24" />
        )}
      </PageBody>
    </>
  );
}

function OnTheHike({ walk, photos, canLike }: { walk: Walk; photos: Photo[]; canLike: boolean }) {
  const { t } = useTranslation();
  const me = useMe();
  const navigate = useNavigate();
  const queries = useQueryClient();
  const { id, base, members, timeZone, owns } = usePlan();
  const { day } = useDates();
  const { distance } = useHikeFacts();
  const when = useWhen();
  const count = useCount();
  const [params, setParams] = useSearchParams();
  const taken = placed(photos, walk, timeZone);
  const i = Math.max(taken.findIndex((p) => p.photo.id === (params.get("photo") ?? params.get("at"))), 0);
  const one = taken[i];
  const person = one && addedBy(one.photo, members);
  // ?at= is the photo picked, ?photo= the one over the whole screen.
  const pick = (at: string) => setParams({ at }, { replace: true, preventScrollReset: true });
  const hide = useMutation({
    mutationFn: () => api.hideWalk(id, walk.id),
    onSuccess: async () => {
      await navigate(`${base}/photos`, { replace: true });
      void queries.invalidateQueries({ queryKey: ["walks", id] });
    },
  });
  const label = (p: Photo) => 
    t(p.video ? "photos.oneVideo" : "photos.one", { name: addedBy(p, members)?.name ?? t("photos.someone"), when: when(p), lasts: lasts(p.video?.seconds ?? 0) });
  return (
    <>
      <div>
        <p className="font-heading text-2xl font-semibold break-words">{walk.name}</p>
        <p className="text-muted-foreground">
          {[day(dayOf(walk, timeZone)), distance(walk.distanceM), count(taken.map((p) => p.photo))].join(", ")}
        </p>
      </div>
      <div className="grid grid-cols-1 items-start gap-4 lg:grid-cols-[3fr_2fr]">
        <TrackMap
          name={walk.name}
          track={walk.track}
          pins={taken.map((p) => ({ id: p.photo.id, at: [p.at[0], p.at[1]], label: label(p.photo), video: !!p.photo.video }))}
          picked={one?.photo.id}
          onPick={pick}
          className="h-[45svh] lg:h-[65svh]"
        />
        {one ? (
          <section aria-label={t(one.photo.video ? "walks.pickedVideo" : "walks.picked")} className="space-y-3">
            <Link
              to={{ search: `?photo=${one.photo.id}` }}
              preventScrollReset
              aria-label={label(one.photo)}
              className="relative block aspect-[4/3] overflow-hidden rounded-lg bg-muted outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            >
              <Small key={one.photo.id} photo={one.photo} className="size-full object-cover" />
              {one.photo.video && <PlayMark />}
            </Link>
            <div className="flex items-center gap-3">
              {person && (
                <span aria-hidden>
                  <Face person={person} className="size-9" />
                </span>
              )}
              <div className="min-w-0 flex-1" role="status">
                <p className="truncate font-medium">{person?.name ?? t("photos.someone")}</p>
                <p className="text-sm text-muted-foreground tabular-nums">{t("walks.at", { when: when(one.photo), far: distance(one.at[2]) })}</p>
              </div>
              <Button variant="outline" size="icon" aria-label={t("photos.previous")} disabled={i === 0} onClick={() => pick(taken[i - 1].photo.id)}>
                <ChevronLeft aria-hidden />
              </Button>
              <Button variant="outline" size="icon" aria-label={t("photos.next")} disabled={i === taken.length - 1} onClick={() => pick(taken[i + 1].photo.id)}>
                <ChevronRight aria-hidden />
              </Button>
            </div>
          </section>
        ) : (
          <p className="text-sm text-muted-foreground">{t("walks.none")}</p>
        )}
      </div>
      <p className="text-sm text-muted-foreground">{t(walk.owner === me.id ? "walks.yours" : "walks.theirs", { name: nameOf(members, walk.owner) ?? t("photos.someone") })}</p>
      {(walk.owner === me.id || owns) && (
        <ConfirmDialog
          trigger={
            <Button variant="outline" className="self-start" loading={hide.isPending}>
              <EyeOff data-icon="inline-start" aria-hidden />
              {t("walks.hide")}
            </Button>
          }
          title={t("walks.hideTitle", { name: walk.name })}
          description={t("walks.hideHint")}
          confirmLabel={t("walks.hide")}
          cancelLabel={t("common.cancel")}
          onConfirm={() => hide.mutate()}
        />
      )}
      {one && params.get("photo") === one.photo.id && (
        <Viewer
          photo={one.photo}
          photos={taken.map((p) => p.photo)}
          canLike={canLike}
          onShow={(photo) => setParams({ photo }, { replace: true, preventScrollReset: true })}
          onClose={() => pick(one.photo.id)}
        />
      )}
    </>
  );
}
