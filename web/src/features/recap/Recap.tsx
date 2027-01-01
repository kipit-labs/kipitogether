import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { Section } from "@kipit-labs/kipitidy/section";

import { useHikeFacts } from "@/features/hikes/useHikes";
import { useMoney } from "@/features/money/useMoney";
import { useCount } from "@/features/photos/useCount";
import { usePhotos } from "@/features/photos/usePhotos";
import { useWalks } from "@/features/photos/walks";
import { usePlan } from "@/features/trips/useTrip";
import { api } from "@/lib/api";

import { AgainSheet } from "./AgainSheet";
import { Cards } from "./Cards";
import { cardsOf } from "./recap";
import { ShareSheet } from "./ShareSheet";

/** A trip that is over, in a few cards over the whole screen: ?card= is the one shown, from 1. What another app keeps is
 * left out when it doesn't answer. */
export function Recap() {
  const { t } = useTranslation();
  const plan = usePlan();
  const { distance } = useHikeFacts();
  const count = useCount();
  const [params, setParams] = useSearchParams();
  const [sheet, setSheet] = useState<"share" | "again">();
  const photos = usePhotos(plan.id);
  const walks = useWalks();
  const money = useMoney();
  if (photos.isPending || walks.isPending || money.isPending) return null; // how many cards there are isn't known yet
  const album = photos.data?.photos ?? [];
  const cards = cardsOf(plan, album, walks.data ?? [], money.data);
  const [first] = cards;
  const walked = cards.find((c) => c.is === "walked");
  const at = Math.min(Number(params.get("card")) || 0, cards.length);
  const close = (then?: "share" | "again") => {
    setParams({}, { replace: true, preventScrollReset: true });
    setSheet(then);
  };
  const facts = [walked && distance(walked.distanceM), album.length > 0 && count(album)].filter(Boolean);
  return (
    <>
      <Link
        to="?card=1"
        preventScrollReset
        aria-label={`${t("recap.play")}: ${t("recap.ready", { count: cards.length })}`}
        className="relative flex h-48 items-end overflow-hidden rounded-xl bg-recap-sky text-recap-ink outline-none focus-visible:ring-3 focus-visible:ring-ring/50 md:h-64"
      >
        {first.is === "trip" && first.photo && <img src={api.photoURL(plan.id, first.photo.id, "file")} alt="" className="absolute inset-0 size-full object-cover" />}
        <span className="dark relative m-3 flex flex-1 items-center justify-between gap-3 rounded-lg bg-background/85 p-3 text-foreground">
          <span className="min-w-0">
            <span className="block font-heading text-lg leading-tight font-semibold">{t("recap.ready", { count: cards.length })}</span>
            {facts.length > 0 && <span className="block text-sm text-muted-foreground">{facts.join(", ")}</span>}
          </span>
          <span aria-hidden className="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-primary-foreground">
            {t("recap.play")}
          </span>
        </span>
      </Link>
      {at > 0 && (
        <Cards cards={cards} at={at - 1} onShow={(i) => setParams({ card: String(i + 1) }, { replace: true, preventScrollReset: true })} onClose={close} among={photos.data?.more || album.length < 2 ? "" : count(album)} />
      )}
      {sheet === "share" && <ShareSheet photos={album.filter((p) => !p.video)} walked={walked} money={money.data} onClose={() => setSheet(undefined)} />}
      {sheet === "again" && <AgainSheet onClose={() => setSheet(undefined)} />}
    </>
  );
}

/** Starts another trip from this one. */
export function GoAgain() {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  return (
    <Section title={t("recap.again")} description={t("recap.againHint")}>
      <Button variant="outline" className="w-full" onClick={() => setOpen(true)}>
        {t("recap.plan")}
      </Button>
      {open && <AgainSheet onClose={() => setOpen(false)} />}
    </Section>
  );
}
