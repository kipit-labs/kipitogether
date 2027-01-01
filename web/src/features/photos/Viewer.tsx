import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ChevronLeft, ChevronRight, Download, Heart, Route as RouteIcon, Trash2 } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useMatch } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { ConfirmDialog } from "@kipit-labs/kipitidy/confirm-dialog";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@kipit-labs/kipitidy/dialog";

import { Face } from "@/features/trips/parts";
import { usePlan } from "@/features/trips/useTrip";
import { api, type Photo } from "@/lib/api";

import { addedBy, lasts } from "./album";
import { Player } from "./Player";
import { dropPhoto, putPhoto } from "./usePhotos";
import { useWhen } from "./useWhen";
import { secondsInto, useWalks } from "./walks";

/** How far a finger goes across to turn to the next photo, in pixels. */
const SWIPE = 50;

/** One photo or video, over the whole screen: among photos, the ones it turns to. */
export function Viewer({ photo, photos, canLike, onShow, onClose }: {
  photo: Photo;
  photos: Photo[];
  canLike: boolean;
  onShow: (id: string) => void;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const { id: trip, base, members, timeZone } = usePlan();
  const queries = useQueryClient();
  const when = useWhen();
  const person = addedBy(photo, members);
  const walks = useWalks().data ?? [];
  const onIt = !!useMatch("/trips/:trip/photos/hike/:walk");
  const walk = onIt || photo.video ? undefined : walks.find((w) => secondsInto(photo.takenAt, w, timeZone) !== undefined);
  const at = photos.findIndex((p) => p.id === photo.id);
  const before = photos[at - 1];
  const after = photos[at + 1];
  const [deleting, setDeleting] = useState(false);
  const touch = useRef<number>(undefined);
  const like = useMutation({
    mutationFn: (p: Photo) => api.likePhoto(trip, p.id, !p.liked),
    onSuccess: (_, p) => putPhoto(queries, trip, { ...p, liked: !p.liked, likes: p.likes + (p.liked ? -1 : 1) }),
  });
  const remove = useMutation({
    mutationFn: (p: Photo) => api.deletePhoto(trip, p.id),
    onSuccess: (_, p) => {
      dropPhoto(queries, trip, p.id);
      if (after ?? before) onShow((after ?? before).id);
      else onClose();
    },
  });
  // On the window: the dialog loses the focus when what had it goes, as a photo deleted does.
  useEffect(() => {
    const turn = (e: KeyboardEvent) => {
      const to = e.target instanceof HTMLVideoElement ? undefined : e.key === "ArrowLeft" ? before : e.key === "ArrowRight" ? after : undefined;
      if (to && !deleting) onShow(to.id);
    };
    window.addEventListener("keydown", turn);
    return () => window.removeEventListener("keydown", turn);
  });
  const name = t(photo.video ? "photos.oneVideo" : "photos.one", { name: person?.name ?? t("photos.someone"), when: when(photo), lasts: lasts(photo.video?.seconds ?? 0) });
  const src = (what: "file" | "thumb") => api.photoURL(trip, photo.id, what);
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent
        closeLabel={t("common.close")}
        className="h-dvh max-h-none max-w-none grid-rows-[auto_minmax(0,1fr)_auto] rounded-none pt-[max(1rem,env(safe-area-inset-top))] pb-[max(1rem,env(safe-area-inset-bottom))] sm:max-w-none"
      >
        <div className="flex min-w-0 items-center gap-3 pr-10">
          {person && (
            <span aria-hidden>
              <Face person={person} className="size-9" />
            </span>
          )}
          <div className="min-w-0 space-y-1">
            <DialogTitle className="truncate">{person?.name ?? t("photos.someone")}</DialogTitle>
            <DialogDescription>{when(photo)}</DialogDescription>
          </div>
        </div>
        <div
          className="relative"
          // One finger, on a photo not zoomed in: else it moves around in it, or in the time of a video.
          onTouchStart={(e) => (touch.current = !photo.video && e.touches.length === 1 && (window.visualViewport?.scale ?? 1) === 1 ? e.touches[0].clientX : undefined)}
          onTouchEnd={(e) => {
            if (touch.current === undefined) return;
            const across = e.changedTouches[0].clientX - touch.current;
            const to = across > SWIPE ? before : across < -SWIPE ? after : undefined;
            if (to) onShow(to.id);
          }}
        >
          {photo.video ? (
            <Player key={photo.id} src={src("file")} poster={src("thumb")} name={name} size={photo.video.size} />
          ) : (
            <>
              {/* The small one shows until the whole one came. */}
              <img key={`${photo.id}-small`} src={src("thumb")} alt="" className="absolute inset-0 size-full object-contain" />
              <img key={photo.id} src={src("file")} alt={name} className="absolute inset-0 size-full object-contain" />
            </>
          )}
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            aria-pressed={photo.liked}
            aria-label={t("photos.like", { count: photo.likes })}
            disabled={!canLike || like.isPending}
            onClick={() => like.mutate(photo)}
          >
            <Heart data-icon="inline-start" aria-hidden className={photo.liked ? "fill-current" : undefined} />
            <span className="tabular-nums">{photo.likes}</span>
          </Button>
          <Button asChild variant="outline" size="icon">
            <a href={src("file")} download aria-label={t("photos.download")}>
              <Download aria-hidden />
            </a>
          </Button>
          {photo.canDelete && (
            <Button variant="outline" size="icon" aria-label={t(photo.video ? "photos.deleteVideo" : "photos.delete")} disabled={remove.isPending} onClick={() => setDeleting(true)}>
              <Trash2 aria-hidden />
            </Button>
          )}
          {walk && (
            <Button asChild variant="outline">
              <Link to={`${base}/photos/hike/${walk.id}?at=${photo.id}`}>
                <RouteIcon data-icon="inline-start" aria-hidden />
                {t("walks.on")}
              </Link>
            </Button>
          )}
          <span className="flex-1" />
          <Button variant="outline" size="icon" aria-label={t("photos.previous")} disabled={!before} onClick={() => before && onShow(before.id)}>
            <ChevronLeft aria-hidden />
          </Button>
          <Button variant="outline" size="icon" aria-label={t("photos.next")} disabled={!after} onClick={() => after && onShow(after.id)}>
            <ChevronRight aria-hidden />
          </Button>
        </div>
        <ConfirmDialog
          open={deleting}
          onOpenChange={setDeleting}
          title={t(photo.video ? "photos.deleteVideoTitle" : "photos.deleteTitle")}
          description={t("photos.deleteHint")}
          confirmLabel={t("common.delete")}
          cancelLabel={t("common.cancel")}
          destructive
          onConfirm={() => remove.mutate(photo)}
        />
      </DialogContent>
    </Dialog>
  );
}
