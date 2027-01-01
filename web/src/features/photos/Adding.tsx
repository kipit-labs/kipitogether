import { cn } from "cn";
import { ImageOff } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { ResponsiveSheetFooter } from "@kipit-labs/kipitidy/responsive-sheet";

import { Sheet } from "@/components/FormSheet";
import { api } from "@/lib/api";
import { errorMessage } from "@/lib/errors";

import { mayRetry, retryPhotos, type Upload } from "./uploads";

/** How the photos being added are doing: closed, they go on. */
export function Adding({ trip, uploads, onClose }: { trip: string; uploads: Upload[]; onClose: () => void }) {
  const { t } = useTranslation();
  const done = uploads.filter((u) => u.state === "done").length;
  const failed = uploads.filter((u) => u.state === "failed");
  const going = done + failed.length < uploads.length;
  const [first] = failed;
  return (
    <Sheet title={t(going ? "photos.adding" : "photos.ended")} description={t("photos.whoSees")} onClose={onClose}>
      <div className="space-y-4 px-4 pb-4">
        <div className="space-y-2">
          <p role="status" className="font-medium tabular-nums">
            {t("photos.progress", { n: done, count: uploads.length })}
          </p>
          <div role="progressbar" aria-label={t("photos.adding")} aria-valuemax={uploads.length} aria-valuenow={done} className="h-2 overflow-hidden rounded-full bg-muted">
            <div className="h-full rounded-full bg-primary" style={{ width: `${(100 * done) / uploads.length}%` }} />
          </div>
        </div>
        <ul aria-hidden className="grid max-h-[40svh] grid-cols-8 gap-1 overflow-y-auto">
          {uploads.map((u) => (
            <li key={u.key} className={cn("flex aspect-square items-center justify-center overflow-hidden rounded-sm bg-muted", u.state === "sending" && "animate-pulse", u.state === "failed" && "text-destructive ring-1 ring-destructive ring-inset")}>
              {u.photo && <img src={api.photoURL(trip, u.photo.id, "thumb")} alt="" className="size-full object-cover" />}
              {u.state === "failed" && <ImageOff className="size-4" />}
            </li>
          ))}
        </ul>
        {first && (
          <div role="alert" className="space-y-1 rounded-lg border p-3">
            <p className="font-medium">{t("photos.failed", { count: failed.length })}</p>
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
        {going && <p className="text-sm text-muted-foreground">{t("photos.keepOpen")}</p>}
      </div>
      <ResponsiveSheetFooter>
        <Button variant={going ? "outline" : "default"} onClick={onClose}>
          {t(going ? "photos.hide" : "photos.done")}
        </Button>
      </ResponsiveSheetFooter>
    </Sheet>
  );
}
