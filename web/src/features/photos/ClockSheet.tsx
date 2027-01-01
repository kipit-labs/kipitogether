import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Minus, Plus } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";

import { FormSheet } from "@/components/FormSheet";
import { usePlan } from "@/features/trips/useTrip";
import { api, type Person, type Photo } from "@/lib/api";
import { clock } from "@/lib/dates";
import { useDates } from "@/lib/useDates";

import { byDay } from "./album";
import { Small } from "./Small";
import { dayOf, moved, secondsInto, useWalks } from "./walks";

const HOUR = 60;
const MOST = 24 * HOUR;

/** Moves the times of all of someone's photos, for a camera whose clock was wrong: two of them say where that puts them. */
export function ClockSheet({ person, photos, onClose }: { person: Person; photos: Photo[]; onClose: () => void }) {
  const { t } = useTranslation();
  const { id, timeZone } = usePlan();
  const { day } = useDates();
  const queries = useQueryClient();
  const walks = useWalks().data ?? [];
  const dated = byDay(photos.filter((p) => p.takenAt)).flatMap((d) => d.photos);
  const was = dated[0]?.shift ?? 0;
  const [shift, setShift] = useState(was);
  const save = useMutation({
    mutationFn: () => api.setClock(id, person.avatarId!, shift),
    onSuccess: async () => {
      await queries.invalidateQueries({ queryKey: ["photos", id] });
      onClose();
    },
  });
  const said = (p: Photo) => moved(p.takenAt, -p.shift);
  // Those of a day with a hike tell the most.
  const telling = dated.filter((p) => walks.some((w) => dayOf(w, timeZone) === p.takenAt.slice(0, 10)));
  const from = telling.length > 1 ? telling : dated;
  const examples = [...new Set([from[0], from[Math.floor(from.length / 2)]])];
  const say = (at: string) => `${day(at.slice(0, 10), { weekday: "short", day: "numeric" })}, ${clock(at.slice(11, 16))}`;
  const hours = shift / HOUR;
  return (
    <FormSheet title={t("clocks.title", { name: person.name })} description={t("clocks.hint")} submit={t("common.save")} busy={save.isPending} onSubmit={() => save.mutate()} onClose={onClose}>
      <div className="flex items-center justify-between gap-3 rounded-lg border p-2">
        <Button type="button" variant="outline" size="icon" aria-label={t("clocks.earlier")} disabled={shift <= -MOST} onClick={() => setShift(shift - HOUR)}>
          <Minus aria-hidden />
        </Button>
        <p role="status" className="font-medium tabular-nums">
          {hours === 0 ? t("clocks.same") : t(hours < 0 ? "clocks.by.earlier" : "clocks.by.later", { count: Math.abs(hours) })}
        </p>
        <Button type="button" variant="outline" size="icon" aria-label={t("clocks.later")} disabled={shift >= MOST} onClick={() => setShift(shift + HOUR)}>
          <Plus aria-hidden />
        </Button>
      </div>
      <ul aria-label={t("clocks.examples")} className="space-y-2">
        {examples.map((p) => {
          const at = moved(said(p), shift);
          const on = walks.find((w) => secondsInto(at, w, timeZone) !== undefined);
          return (
            <li key={p.id} className="flex items-center gap-3">
              <span className="size-16 shrink-0 overflow-hidden rounded-md bg-muted">
                <Small photo={p} className="size-full object-cover" />
              </span>
              <div className="min-w-0">
                <p className="tabular-nums">
                  {say(said(p))} → <span className="font-medium">{say(at)}</span>
                </p>
                {walks.length > 0 && <p className="truncate text-sm text-muted-foreground">{on ? t("clocks.during", { name: on.name }) : t("clocks.notDuring")}</p>}
              </div>
            </li>
          );
        })}
      </ul>
    </FormSheet>
  );
}
