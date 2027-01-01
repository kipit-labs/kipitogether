import { type ReactNode, useEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@kipit-labs/kipitidy/dialog";
import { cn } from "cn";

import { Outline } from "@/features/hikes/Drawing";
import { useHikeFacts } from "@/features/hikes/useHikes";
import { formatAmount } from "@/features/money/amounts";
import { addedBy, lasts } from "@/features/photos/album";
import { Player } from "@/features/photos/Player";
import { PlayMark } from "@/features/photos/PlayMark";
import { Small } from "@/features/photos/Small";
import { useWhen } from "@/features/photos/useWhen";
import { dayOf, useWalk } from "@/features/photos/walks";
import { Face } from "@/features/trips/parts";
import { usePlan } from "@/features/trips/useTrip";
import { api, type Money, type Photo } from "@/lib/api";
import { useMe } from "@/lib/auth";
import { clock, whereItIs } from "@/lib/dates";
import { useDates } from "@/lib/useDates";

import { type Card, type Did, perPerson, spending } from "./recap";
import { useNames } from "./useNames";

const SWIPE = 50;

/** A lesser button on a card. */
const SOFT = "bg-recap-ink/10 text-recap-ink hover:bg-recap-ink/20";

/** A card's colour, its picture, and what it says. */
type Look = { color: string; picture: ReactNode; says: ReactNode };

/** The cards, one at a time over the whole screen; onClose says what to open next. among is how many photos and videos
 * the trip has, "" when that isn't known or there is one. */
export function Cards({ cards, at, among, onShow, onClose }: {
  cards: Card[];
  at: number;
  among: string;
  onShow: (i: number) => void;
  onClose: (then?: "share" | "again") => void;
}) {
  const { t } = useTranslation();
  const touch = useRef<number>(undefined);
  const turn = (by: number) => cards[at + by] && onShow(at + by);
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (e.target instanceof HTMLVideoElement) return; // they move in its time
      if (e.key === "ArrowLeft") turn(-1);
      if (e.key === "ArrowRight") turn(1);
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  });
  const { color, picture, says } = useLook(cards[at], among, onClose);
  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent
        closeLabel={t("common.close")}
        className="dark flex h-dvh max-h-none max-w-none flex-col gap-3 rounded-none bg-background px-0 pt-[max(0.75rem,env(safe-area-inset-top))] pb-[max(0.75rem,env(safe-area-inset-bottom))] text-foreground sm:max-w-none md:items-center md:justify-center md:gap-4 md:p-8"
      >
        <DialogTitle className="sr-only">{t("recap.title")}</DialogTitle>
        <div className="flex w-full max-w-5xl items-center gap-1.5 py-2 pr-14 pl-4 md:px-0">
          {cards.map((c, i) => (
            <span key={c.is} aria-hidden className={cn("h-1 flex-1 rounded-full", i <= at ? "bg-foreground" : "bg-foreground/30")} />
          ))}
          <DialogDescription className="sr-only">{t("recap.card", { n: at + 1, count: cards.length })}</DialogDescription>
        </div>
        <div
          className={cn("flex min-h-0 w-full max-w-5xl flex-1 flex-col overflow-hidden text-recap-ink md:max-h-[36rem] md:flex-row md:rounded-2xl", color)}
          onTouchStart={(e) => (touch.current = e.touches.length === 1 && !(e.target instanceof HTMLVideoElement) ? e.touches[0].clientX : undefined)}
          onTouchEnd={(e) => {
            if (touch.current === undefined) return;
            const across = e.changedTouches[0].clientX - touch.current;
            if (Math.abs(across) > SWIPE) turn(across > 0 ? -1 : 1);
          }}
        >
          <div className="relative min-h-0 flex-1">{picture}</div>
          <div role="status" className="space-y-2 p-6 text-base md:w-2/5 md:self-center md:p-10">
            {says}
          </div>
        </div>
        <div className="grid w-full max-w-5xl grid-cols-[1fr_2fr] gap-2 px-4 md:flex md:justify-between md:px-0">
          <Button variant="outline" disabled={at === 0} onClick={() => turn(-1)}>
            {t("recap.back")}
          </Button>
          {at < cards.length - 1 && <Button onClick={() => turn(1)}>{t("recap.next")}</Button>}
        </div>
      </DialogContent>
    </Dialog>
  );
}

function useLook(card: Card, among: string, onClose: (then?: "share" | "again") => void): Look {
  const { t, i18n } = useTranslation();
  const plan = usePlan();
  const me = useMe();
  const names = useNames();
  const when = useWhen();
  const { day, range } = useDates();
  const { distance, up } = useHikeFacts();
  switch (card.is) {
    case "trip": {
      const others = plan.members.filter((m) => m.person.id !== me.id).map((m) => m.person);
      return {
        color: "bg-recap-sky",
        picture: card.photo ? (
          <Picture photo={card.photo} />
        ) : (
          <div aria-hidden className="flex size-full flex-wrap content-center justify-center gap-3 p-8">
            {plan.members.map((m) => (
              <Face key={m.person.id} person={m.person} className="size-16" />
            ))}
          </div>
        ),
        says: (
          <>
            <Title>{plan.name}</Title>
            <p>{range(plan)}</p>
            {others.length > 0 && <p>{t("recap.with", { names: names(others.map((p) => p.name)) })}</p>}
          </>
        ),
      };
    }
    case "walked": {
      const [w] = card.walks;
      const time = (ms: number) => clock(whereItIs(plan.timeZone, new Date(ms)).time);
      const start = Date.parse(w.startedAt);
      return {
        color: "bg-recap-clay",
        picture: <Way walk={w.id} />,
        says: (
          <>
            <Big>{distance(card.distanceM)}</Big>
            <p>
              {card.walks.length > 1
                ? t("recap.walkedMany", { count: card.walks.length, up: up(card), name: w.name, far: distance(w.distanceM) })
                : t("recap.walked", { up: up(card), name: w.name, day: day(dayOf(w, plan.timeZone)), from: time(start), to: time(start + w.durationS * 1000) })}
            </p>
          </>
        ),
      };
    }
    case "liked": {
      const said = { name: addedBy(card.photo, plan.members)?.name ?? t("photos.someone"), when: when(card.photo), all: among };
      const { video } = card.photo;
      const url = (what: "file" | "thumb") => api.photoURL(plan.id, card.photo.id, what);
      return {
        color: "bg-recap-sun",
        picture: video ? (
          <Player src={url("file")} poster={url("thumb")} name={t("photos.oneVideo", { ...said, lasts: lasts(video.seconds) })} size={video.size} />
        ) : (
          <Picture photo={card.photo} />
        ),
        says: (
          <>
            <Title>{t(video ? "recap.likedVideo" : "recap.liked")}</Title>
            <p>{t(!card.photo.takenAt ? "recap.likedNoDate" : among ? "recap.likedByAmong" : "recap.likedBy", said)}</p>
          </>
        ),
      };
    }
    case "who": {
      const done = plan.todos.filter((x) => x.done).length;
      const all = plan.todos.length;
      return {
        color: "bg-recap-sand",
        picture: <Who did={card.did} />,
        says: (
          <>
            <Title>{t("recap.who")}</Title>
            {all > 0 && <p>{done === all ? t("recap.allDone", { count: all }) : t("recap.someDone", { n: done, count: all })}</p>}
          </>
        ),
      };
    }
    case "cost": {
      const { money } = card;
      const show = (amount: number) => formatAmount(amount, money.currency, i18n.language);
      const mine = money.members.find((m) => m.me)?.balance ?? 0;
      return {
        color: "bg-recap-mint",
        picture: <Spent money={money} show={show} />,
        says: (
          <>
            <Big>{show(money.spent)}</Big>
            <p>{money.members.length > 1 ? t("recap.cost", { each: show(perPerson(money)) }) : t("recap.costAlone")}</p>
            {money.members.length > 1 && <p>{mine === 0 ? t("recap.even") : t(mine > 0 ? "recap.owed" : "recap.owe", { amount: show(Math.abs(mine)) })}</p>}
          </>
        ),
      };
    }
    case "end":
      return {
        color: "bg-recap-dusk",
        picture: (
          <div aria-hidden className="grid size-full auto-rows-fr grid-cols-3 gap-1">
            {card.photos.map((p) => (
              <div key={p.id} className="relative min-h-0 bg-recap-ink/20">
                <Small photo={p} className="absolute inset-0 size-full object-cover" />
                {p.video && <PlayMark />}
              </div>
            ))}
          </div>
        ),
        says: (
          <>
            <Title>{t("recap.end")}</Title>
            <div className="grid gap-2 pt-2">
              <Button className="bg-recap-ink text-foreground hover:bg-recap-ink/85" onClick={() => onClose("share")}>{t("recap.share")}</Button>
              <Button className={SOFT} onClick={() => onClose("again")}>
                {t("recap.plan")}
              </Button>
              {card.photos.length > 0 && (
                <Button asChild className={SOFT}>
                  <Link to={`${plan.base}/photos`}>{t("recap.album")}</Link>
                </Button>
              )}
            </div>
          </>
        ),
      };
  }
}

const Title = ({ children }: { children: ReactNode }) => <p className="font-heading text-3xl leading-tight font-semibold break-words">{children}</p>;
const Big = ({ children }: { children: ReactNode }) => <p className="font-heading text-6xl font-semibold tracking-tight tabular-nums">{children}</p>;

/** A photo over the whole of its place, the small one until it came. */
function Picture({ photo }: { photo: Photo }) {
  const { id } = usePlan();
  return (["thumb", "file"] as const).map((what) => (
    <img key={`${photo.id}-${what}`} src={api.photoURL(id, photo.id, what)} alt="" className="absolute inset-0 size-full object-cover" />
  ));
}

function Way({ walk }: { walk: string }) {
  const track = useWalk(walk).data?.track;
  return <div className="absolute inset-4 [&_svg]:text-recap-ink">{track && <Outline track={track} />}</div>;
}

function Who({ did }: { did: Did[] }) {
  const { t } = useTranslation();
  const names = useNames();
  return (
    <ul aria-label={t("recap.who")} className="flex size-full flex-col gap-4 overflow-y-auto p-6 md:p-10">
      {did.map(({ person, ...what }, i) => (
        <li key={person.id} className={cn("flex items-center gap-3", i === 0 && "mt-auto", i === did.length - 1 && "mb-auto")}>
          <span aria-hidden>
            <Face person={person} className="size-11" />
          </span>
          <span className="min-w-0">
            <span className="block font-semibold break-words">{person.name}</span>
            {names((["walks", "todos", "photos", "videos"] as const).filter((k) => what[k] > 0).map((k) => t(`recap.did.${k}`, { count: what[k] })))}
          </span>
        </li>
      ))}
    </ul>
  );
}

function Spent({ money, show }: { money: Money; show: (amount: number) => string }) {
  const { t } = useTranslation();
  const by = spending(money);
  const most = Math.max(...by.map((c) => c.spent));
  return (
    <ul aria-label={t("money.category")} className="flex size-full flex-col justify-center gap-4 p-6 text-base md:p-10">
      {by.map((c) => (
        <li key={c.id}>
          <span className="flex justify-between gap-3">
            <span className="min-w-0 truncate font-medium">{c.name || t("recap.otherSpent")}</span>
            <span className="tabular-nums">{show(c.spent)}</span>
          </span>
          <span aria-hidden className="mt-1 block h-3 rounded bg-recap-ink" style={{ width: `${(c.spent / most) * 100}%` }} />
        </li>
      ))}
    </ul>
  );
}
