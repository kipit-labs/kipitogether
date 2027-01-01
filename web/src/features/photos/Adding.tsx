import { cn } from "cn";
import { ImageOff, Play } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { ResponsiveSheetFooter } from "@kipit-labs/kipitidy/responsive-sheet";

import { Sheet } from "@/components/FormSheet";
import { errorMessage } from "@/lib/errors";

import { megabytes } from "./album";
import { Small } from "./Small";
import { mayRetry, pauseVideo, pending, resumeVideo, retryPhotos, type Upload } from "./uploads";

/** How the photos and videos being added are doing: closed, they go on. */
export function Adding({ trip, uploads, onClose }: { trip: string; uploads: Upload[]; onClose: () => void }) {
  const { t } = useTranslation();
  const photos = uploads.filter((u) => !u.video);
  const videos = uploads.filter((u) => u.video);
  const both = videos.length > 0;
  const done = photos.filter((u) => u.state === "done").length;
  const failed = uploads.filter((u) => u.state === "failed");
  const going = uploads.some(pending);
  const [first] = failed;
  return (
    <Sheet title={t(going ? (both ? "photos.addingBoth" : "photos.adding") : both ? "photos.endedBoth" : "photos.ended")} description={t("photos.whoSees")} onClose={onClose}>
      <div className="space-y-4 px-4 pb-4">
        {photos.length > 0 && (
          <>
            <div className="space-y-2">
              <p role="status" className="font-medium tabular-nums">
                {t(both ? "photos.photosProgress" : "photos.progress", { n: done, count: photos.length })}
              </p>
              <Bar name={t("photos.adding")} n={done} of={photos.length} />
            </div>
            <ul aria-hidden className="grid max-h-[40svh] grid-cols-8 gap-1 overflow-y-auto">
              {photos.map((u) => (
                <li key={u.key} className={cn("flex aspect-square items-center justify-center overflow-hidden rounded-sm bg-muted", u.state === "sending" && "animate-pulse", u.state === "failed" && "text-destructive ring-1 ring-destructive ring-inset")}>
                  {u.photo && <Small photo={u.photo} className="size-full object-cover" />}
                  {u.state === "failed" && <ImageOff className="size-4" />}
                </li>
              ))}
            </ul>
          </>
        )}
        {both && (
          <ul aria-label={t("photos.videos", { count: videos.length })} className="space-y-4">
            {videos.map((u) => (
              <VideoRow key={u.key} upload={u} />
            ))}
          </ul>
        )}
        {first && (
          <div role="alert" className="space-y-1 rounded-lg border p-3">
            <p className="font-medium">{t(both ? "photos.failedBoth" : "photos.failed", { count: failed.length })}</p>
            <p className="text-sm break-words text-muted-foreground">
              {first.file.name}: {errorMessage(first.error)}
            </p>
            {failed.some(mayRetry) && (
              <Button variant="outline" size="sm" className="mt-2" onClick={() => retryPhotos(trip)}>
                {t("common.retry")}
              </Button>
            )}
          </div>
        )}
        {going && <p className="text-sm text-muted-foreground">{t(both ? "photos.keepOpenVideo" : "photos.keepOpen")}</p>}
      </div>
      <ResponsiveSheetFooter>
        <Button variant={going ? "outline" : "default"} onClick={onClose}>
          {t(going ? "photos.hide" : "photos.done")}
        </Button>
      </ResponsiveSheetFooter>
    </Sheet>
  );
}

function Bar({ name, n, of }: { name: string; n: number; of: number }) {
  return (
    <div role="progressbar" aria-label={name} aria-valuemax={of} aria-valuenow={n} className="h-2 overflow-hidden rounded-full bg-muted">
      <div className="h-full rounded-full bg-primary" style={{ width: `${(100 * n) / of}%` }} />
    </div>
  );
}

/** A video being sent, which takes minutes: how far it is, and to stop it for a while. */
function VideoRow({ upload: u }: { upload: Upload }) {
  const { t } = useTranslation();
  const { name, size } = u.file;
  const of = megabytes(size);
  const n = u.sent && megabytes(u.sent);
  const says = {
    waiting: t(u.sent ? "photos.sent" : "photos.waiting", { n, of }),
    sending: t("photos.sent", { n, of }),
    lost: t("photos.lost", { n, of }),
    paused: t("photos.paused", { n, of }),
    failed: errorMessage(u.error),
    done: t("photos.inVideo"),
  }[u.state];
  return (
    <li className="flex items-start gap-3">
      <span aria-hidden className={cn("flex size-12 shrink-0 items-center justify-center overflow-hidden rounded-md bg-muted", u.state === "sending" && "animate-pulse")}>
        {u.photo ? <Small photo={u.photo} className="size-full object-cover" /> : <Play className="size-4" />}
      </span>
      <div className="min-w-0 flex-1 space-y-1.5">
        <p className="truncate font-medium">{name}</p>
        <p className={cn("text-sm text-muted-foreground tabular-nums", u.state === "failed" && "text-destructive")}>{says}</p>
        {pending(u) && <Bar name={name} n={u.sent} of={size} />}
      </div>
      {pending(u) && (
        <Button
          variant="outline"
          size="sm"
          aria-label={t(u.state === "paused" ? "photos.goOnOne" : "photos.pauseOne", { name })}
          onClick={() => (u.state === "paused" ? resumeVideo : pauseVideo)(u.key)}
        >
          {t(u.state === "paused" ? "photos.goOn" : "photos.pause")}
        </Button>
      )}
    </li>
  );
}
