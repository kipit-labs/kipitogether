import { useQueryClient } from "@tanstack/react-query";
import { Clock, Heart, Images, Plus } from "lucide-react";
import { useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useSearchParams } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { EmptyState } from "@kipit-labs/kipitidy/empty-state";
import { FileDropOverlay } from "@kipit-labs/kipitidy/file-picker";
import { Loading } from "@kipit-labs/kipitidy/loading";
import { PageBody } from "@kipit-labs/kipitidy/top-bar";

import { Unread } from "@/components/Unread";
import { TopBar } from "@/features/layout/TopBar";
import { Face } from "@/features/trips/parts";
import { usePlan } from "@/features/trips/useTrip";
import { api, type Photo, type Photos } from "@/lib/api";
import { useMe } from "@/lib/auth";
import { useDates } from "@/lib/useDates";

import { Adding } from "./Adding";
import { ClockSheet } from "./ClockSheet";
import { DayWalks } from "./DayWalks";
import { addedBy, byDay, peopleOf } from "./album";
import { addPhotos, clearPhotos, useUploads } from "./uploads";
import { ACCEPT, putPhoto, usePhotos } from "./usePhotos";
import { useWhen } from "./useWhen";
import { Viewer } from "./Viewer";

/** The trip's photos, kept in kipitdocs: everyone's, by day. */
export function PhotosPage() {
  const { t } = useTranslation();
  const { id, base, name } = usePlan();
  const { data, error, isPending, isFetching, refetch } = usePhotos(id);
  const queries = useQueryClient();
  const uploads = useUploads().filter((u) => u.trip === id);
  const [shown, setShown] = useState(false);
  const picker = useRef<HTMLInputElement>(null);
  const add = (files: File[]) => {
    if (files.length === 0) return;
    addPhotos(id, files, (photo) => putPhoto(queries, id, photo));
    setShown(true);
  };
  const button = data?.canAdd && (
    <Button onClick={() => picker.current?.click()}>
      <Plus data-icon="inline-start" aria-hidden />
      {t("photos.add")}
    </Button>
  );
  const done = uploads.filter((u) => u.state === "done").length;
  return (
    <FileDropOverlay page title={t("photos.drop")} disabled={!data?.canAdd} onFiles={add}>
      <TopBar crumbs={[{ label: name, link: <Link to={base} /> }, { label: t("nav.photos") }]} actions={button} />
      <PageBody>
        {uploads.length > 0 && done < uploads.length && !shown && (
          <Button variant="outline" className="self-start tabular-nums" onClick={() => setShown(true)}>
            {t("photos.progress", { n: done, count: uploads.length })}
          </Button>
        )}
        {data ? (
          data.photos.length === 0 ? (
            <EmptyState icon={Images} title={t("photos.empty")} description={t("photos.whoSees")} action={button} />
          ) : (
            <Album data={data} />
          )
        ) : isPending ? (
          <Loading className="py-24" />
        ) : data === null ? (
          <p className="text-sm text-muted-foreground">{t("photos.none")}</p>
        ) : (
          <Unread title={t("nav.photos")} signInHint={t("photos.signInHint")} error={error} retrying={isFetching} onRetry={() => void refetch()} />
        )}
      </PageBody>
      <input
        ref={picker}
        type="file"
        hidden
        multiple
        accept={ACCEPT}
        onChange={(e) => {
          add([...(e.target.files ?? [])]);
          e.target.value = ""; // the same ones can be picked again
        }}
      />
      {shown && uploads.length > 0 && (
        <Adding
          trip={id}
          uploads={uploads}
          onClose={() => {
            setShown(false);
            if (!uploads.some((u) => u.state === "waiting" || u.state === "sending")) clearPhotos(id);
          }}
        />
      )}
    </FileDropOverlay>
  );
}

function Album({ data }: { data: Photos }) {
  const { t } = useTranslation();
  const { members, owns } = usePlan();
  const me = useMe();
  const { day } = useDates();
  const [setting, setSetting] = useState(false);
  const [who, setWho] = useState("");
  const [params, setParams] = useSearchParams();
  const people = peopleOf(data.photos, members);
  // Whoever's last photo went is no choice any more: everyone's then.
  const person = people.find((p) => p.id === who);
  const chosen = person?.id ?? "";
  const days = byDay(data.photos.filter((p) => !chosen || addedBy(p, members)?.id === chosen));
  const photos = days.flatMap((d) => d.photos);
  const open = data.photos.find((p) => p.id === params.get("photo"));
  const show = (photo?: string) => setParams(photo ? { photo } : {}, { replace: true, preventScrollReset: true });
  return (
    <>
      {people.length > 1 && (
        <div role="group" aria-label={t("photos.whose")} className="flex flex-wrap gap-2">
          <Button size="sm" variant={chosen ? "outline" : "secondary"} aria-pressed={!chosen} onClick={() => setWho("")}>
            {t("photos.everyone")}
          </Button>
          {people.map((p) => (
            <Button key={p.id} size="sm" variant={chosen === p.id ? "secondary" : "outline"} aria-pressed={chosen === p.id} onClick={() => setWho(p.id)}>
              <span aria-hidden>
                <Face person={p} className="size-5" />
              </span>
              {p.name}
            </Button>
          ))}
        </div>
      )}
      {days.map((d) => {
        const title = d.date ? day(d.date) : t("photos.noDate");
        return (
          <section key={d.date} aria-label={title} className="space-y-2">
            <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
              <h2 className="font-heading text-lg font-semibold">{title}</h2>
              <span className="flex-1 text-sm text-muted-foreground tabular-nums">{t("photos.count", { count: d.photos.length })}</span>
              {d.date && <DayWalks date={d.date} />}
            </div>
            <ul className="grid grid-cols-3 gap-1 md:grid-cols-[repeat(auto-fill,minmax(11rem,1fr))] md:gap-2">
              {d.photos.map((p) => (
                <Tile key={p.id} photo={p} />
              ))}
            </ul>
          </section>
        );
      })}
      {person && (owns || person.id === me.id) && photos.some((p) => p.takenAt) && (
        <Button variant="outline" className="self-start" onClick={() => setSetting(true)}>
          <Clock data-icon="inline-start" aria-hidden />
          {t("clocks.wrong", { name: person.name })}
        </Button>
      )}
      {person && setting && <ClockSheet person={person} photos={photos} onClose={() => setSetting(false)} />}
      {data.more && <p className="text-sm text-muted-foreground">{t("photos.more", { count: data.photos.length })}</p>}
      {open && <Viewer photo={open} photos={photos} canLike={data.canLike} onShow={show} onClose={() => show()} />}
    </>
  );
}

function Tile({ photo }: { photo: Photo }) {
  const { t } = useTranslation();
  const { id, members } = usePlan();
  const when = useWhen();
  const person = addedBy(photo, members);
  return (
    <li className="relative aspect-square">
      <Link
        to={{ search: `?photo=${photo.id}` }}
        preventScrollReset
        aria-label={t("photos.one", { name: person?.name ?? t("photos.someone"), when: when(photo) })}
        className="block size-full overflow-hidden rounded-md bg-muted outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
      >
        <img src={api.photoURL(id, photo.id, "thumb")} alt="" loading="lazy" className="size-full object-cover" />
      </Link>
      {person && (
        <span aria-hidden className="pointer-events-none absolute bottom-1 left-1">
          <Face person={person} className="size-6 ring-2 ring-background" />
        </span>
      )}
      {photo.likes > 0 && (
        <span className="pointer-events-none absolute right-1 bottom-1 flex items-center gap-1 rounded-full bg-background/85 px-1.5 py-0.5 text-xs tabular-nums">
          <Heart aria-hidden className={photo.liked ? "size-3 fill-current" : "size-3"} />
          <span className="sr-only">{t("photos.like", { count: photo.likes })}</span>
          <span aria-hidden>{photo.likes}</span>
        </span>
      )}
    </li>
  );
}
