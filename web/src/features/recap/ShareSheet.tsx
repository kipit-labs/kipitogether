import { useEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { CheckboxField } from "@kipit-labs/kipitidy/checkbox-field";

import { Sheet } from "@/components/FormSheet";
import { useHikeFacts } from "@/features/hikes/useHikes";
import { formatAmount } from "@/features/money/amounts";
import { usePlan } from "@/features/trips/useTrip";
import { api, type Money, type Photo } from "@/lib/api";
import { daysBetween } from "@/lib/dates";
import { useDates } from "@/lib/useDates";

import { draw } from "./picture";
import { byLikes, type Card, perPerson } from "./recap";
import { useNames } from "./useNames";

const FILE = "trip.jpg"; // not the trip's name, which the picture may leave out

const canShare = () => !!navigator.canShare?.({ files: [new File([], FILE, { type: "image/jpeg" })] });

/** Makes a picture of the trip for people outside of it: its name, who was there and what it cost are left out until asked for. */
export function ShareSheet({ onClose, ...trip }: Shared & { onClose: () => void }) {
  const { t } = useTranslation();
  return (
    <Sheet title={t("recap.share")} description={t("share.hint")} className="md:max-w-2xl" onClose={onClose}>
      <Making {...trip} />
    </Sheet>
  );
}

type Shared = { photos: Photo[]; walked?: Extract<Card, { is: "walked" }>; money?: Money | null };

/** In the sheet, which puts its content in the page after its own effects: the canvas has to be there to be drawn on. */
function Making({ photos, walked, money }: Shared) {
  const { t, i18n } = useTranslation();
  const plan = usePlan();
  const names = useNames();
  const { day } = useDates();
  const { distance, up } = useHikeFacts();
  const canvas = useRef<HTMLCanvasElement>(null);
  const [on, setOn] = useState({ photo: photos.length > 0, distance: true, name: false, names: false, cost: false });
  const [at, setAt] = useState(0);
  const [made, setMade] = useState<{ of: string; blob?: Blob; url?: string }>();
  const best = byLikes(photos);
  const many = plan.members.length > 1;
  const costs = !!money && money.spent > 0 && money.members.length > 0;
  const title = on.name ? plan.name : t("share.in", { count: daysBetween(plan.starts, plan.ends) + 1, month: day(plan.starts, { month: "long", year: "numeric" }) });
  const lines = [
    on.distance && walked && t("share.walked", { far: distance(walked.distanceM), up: up(walked) }),
    many && (on.names ? names(plan.members.map((m) => m.person.name)) : t("share.friends", { count: plan.members.length })),
    on.cost && costs && t("share.each", { each: formatAmount(perPerson(money), money.currency, i18n.language) }),
  ].filter((x) => typeof x === "string");
  const photo = on.photo ? api.photoURL(plan.id, best[at].id, "file") : undefined;
  const drawn = JSON.stringify({ photo, title, lines });
  useEffect(() => {
    const stop = new AbortController();
    let url = "";
    draw(canvas.current!, JSON.parse(drawn), stop.signal).then(
      (blob) => {
        if (!blob || stop.signal.aborted) return;
        url = URL.createObjectURL(blob);
        setMade({ of: drawn, blob, url });
      },
      () => !stop.signal.aborted && setMade({ of: drawn }),
    );
    return () => {
      stop.abort();
      URL.revokeObjectURL(url);
    };
  }, [drawn]);
  const field = (key: keyof typeof on, label: string, description?: string) => (
    <CheckboxField key={key} label={label} description={description} checked={on[key]} onCheckedChange={(v) => setOn({ ...on, [key]: v })} />
  );
  const now = made?.of === drawn ? made : undefined; // else it is being made
  const ready = now?.blob;
  return (
    <div className="grid grid-cols-1 items-start gap-5 px-4 pb-4 md:grid-cols-2">
      <canvas ref={canvas} role="img" aria-label={t("share.preview", { text: [title, ...lines].join(", ") })} className="mx-auto aspect-[4/5] w-full max-w-56 rounded-lg bg-muted md:max-w-none" />
      <div className="space-y-4">
        {best.length > 0 && field("photo", t("share.photo"))}
        {walked && field("distance", t("share.distance"))}
        {field("name", t("share.name"), t("share.nameHint"))}
        {many && field("names", t("share.names"))}
        {costs && field("cost", t("share.cost"))}
        {now && !ready && (
          <p role="alert" className="text-sm text-destructive">
            {t("share.failed")}
          </p>
        )}
        <div className="grid gap-2">
          {best.length > 1 && (
            <Button variant="outline" disabled={!on.photo} onClick={() => setAt((at + 1) % best.length)}>
              {t("share.otherPhoto")}
            </Button>
          )}
          {canShare() ? (
            <Button
              disabled={!ready}
              // Made before the tap: Safari shares only right after one. Closing the phone's sheet rejects too.
              onClick={() => ready && void navigator.share({ files: [new File([ready], FILE, { type: "image/jpeg" })] }).catch(() => {})}
            >
              {t("share.share")}
            </Button>
          ) : ready ? (
            <Button asChild>
              <a href={now?.url} download={FILE}>
                {t("share.save")}
              </a>
            </Button>
          ) : (
            <Button disabled>{t("share.save")}</Button>
          )}
        </div>
      </div>
    </div>
  );
}
