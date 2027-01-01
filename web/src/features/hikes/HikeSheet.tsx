import { ExternalLink, Mountain } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { FloatingInput } from "@kipit-labs/kipitidy/floating-input";
import { FloatingSelect } from "@kipit-labs/kipitidy/floating-select";
import { ResponsiveSheet, ResponsiveSheetContent, ResponsiveSheetDescription, ResponsiveSheetHeader, ResponsiveSheetTitle } from "@kipit-labs/kipitidy/responsive-sheet";

import { FormSheet } from "@/components/FormSheet";
import { Unread } from "@/components/Unread";
import { useDayName } from "@/features/plan/useDayName";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type Hike } from "@/lib/api";
import { clock, dayCount } from "@/lib/dates";

import { Profile } from "./Drawing";
import { useCanAddHike, useHikeFacts, usePlannedHikes } from "./useHikes";
import { backAt, darkAt, dateOf, endOf, timeOf } from "./walk";

export function HikeButton({ onClick }: { onClick: () => void }) {
  const { t } = useTranslation();
  if (!useCanAddHike()) return null;
  return (
    <Button variant="outline" onClick={onClick}>
      <Mountain data-icon="inline-start" aria-hidden />
      {t("hikes.hike")}
    </Button>
  );
}

/** Puts one of the person's planned hikes on a day of the trip. */
export function HikeSheet({ day, onClose }: { day: number; onClose: () => void }) {
  const [hike, setHike] = useState<Hike>();
  if (hike) return <When hike={hike} day={day} onBack={() => setHike(undefined)} onClose={onClose} />;
  return <Pick onPick={setHike} onClose={onClose} />;
}

function Pick({ onPick, onClose }: { onPick: (h: Hike) => void; onClose: () => void }) {
  const { t } = useTranslation();
  const facts = useHikeFacts();
  const { data, error, isFetching, refetch } = usePlannedHikes();
  return (
    <ResponsiveSheet open onOpenChange={(open) => !open && onClose()}>
      <ResponsiveSheetContent closeLabel={t("common.close")}>
        <ResponsiveSheetHeader>
          <ResponsiveSheetTitle>{t("hikes.add")}</ResponsiveSheetTitle>
          <ResponsiveSheetDescription>{t(data?.hikes.length === 0 ? "hikes.none" : "hikes.pick")}</ResponsiveSheetDescription>
        </ResponsiveSheetHeader>
        <div className="space-y-4 px-4 pb-6">
          {data ? (
            <>
              <ul aria-label={t("hikes.pick")} className="space-y-2">
                {data.hikes.map((h) => (
                  <li key={h.id}>
                    <button
                      type="button"
                      onClick={() => onPick(h)}
                      className="grid w-full grid-cols-[1fr_6rem] items-center gap-3 rounded-lg border p-3 text-left outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
                    >
                      <span className="min-w-0">
                        <span className="block font-medium break-words">{h.name}</span>
                        <span className="block text-sm text-muted-foreground">{facts.line(h)}</span>
                      </span>
                      <Profile hike={h} className="h-10" />
                    </button>
                  </li>
                ))}
              </ul>
              <Button asChild variant="outline">
                <a href={data.url} target="_blank" rel="noreferrer">
                  <ExternalLink data-icon="inline-start" aria-hidden />
                  {t(data.hikes.length === 0 ? "hikes.planOne" : "hikes.planAnother")}
                </a>
              </Button>
            </>
          ) : (
            <Unread title={t("hikes.pick")} signInHint={t("hikes.signInHint")} error={error} retrying={isFetching} onRetry={() => void refetch()} />
          )}
        </div>
      </ResponsiveSheetContent>
    </ResponsiveSheet>
  );
}

function When({ hike, day: first, onBack, onClose }: { hike: Hike; day: number; onBack: () => void; onClose: () => void }) {
  const { t } = useTranslation();
  const plan = usePlan();
  const dayName = useDayName();
  const facts = useHikeFacts();
  const [day, setDay] = useState(first);
  const [starts, setStarts] = useState("09:00");
  const save = useChange(() => api.addHike(plan.id, { hike: hike.id, day, starts, ends: endOf(hike, starts) }), onClose);
  const days = Array.from({ length: dayCount(plan, plan.events) + (plan.starts ? 0 : 1) }, (_, i) => i + 1);
  const dark = darkAt(hike.near, dateOf(plan, day), plan.timeZone);
  const back = starts ? backAt(hike, starts) : undefined;
  const late = back !== undefined && dark !== undefined && back > dark;
  return (
    <FormSheet title={t("hikes.add")} submit={t("papers.save")} busy={save.isPending} onClose={onClose} onSubmit={() => save.mutate()}>
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="font-medium break-words">{hike.name}</p>
          <p className="text-sm text-muted-foreground">{facts.line(hike)}</p>
        </div>
        <Button variant="outline" size="sm" onClick={onBack}>
          {t("common.change")}
        </Button>
      </div>
      <Profile hike={hike} className="h-14" />
      <div className="grid grid-cols-2 gap-3">
        <FloatingSelect label={t("plan.day")} value={String(day)} onValueChange={(v) => setDay(Number(v))} options={days.map((n) => ({ value: String(n), label: dayName(n) }))} />
        <FloatingInput type="time" label={t("hikes.leaves")} value={starts} onChange={(e) => setStarts(e.target.value)} />
      </div>
      {back !== undefined && (
        <p role="status" className={late ? "font-medium text-warning" : undefined}>
          {t(late ? "hikes.late" : "hikes.back", { back: clock(timeOf(back)), dark: dark === undefined ? "" : clock(timeOf(dark)) })}{" "}
          {!late && dark !== undefined && <span className="text-muted-foreground">{t("hikes.dark", { dark: clock(timeOf(dark)) })}</span>}
        </p>
      )}
      <p className="text-sm text-muted-foreground">{t("hikes.seen")}</p>
    </FormSheet>
  );
}
