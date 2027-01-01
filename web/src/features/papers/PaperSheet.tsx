import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback, useState } from "react";
import { useTranslation } from "react-i18next";
import { toast } from "sonner";
import { Button } from "@kipit-labs/kipitidy/button";
import { Segmented, SegmentedItem } from "@kipit-labs/kipitidy/segmented";
import { Spinner } from "@kipit-labs/kipitidy/spinner";

import { Sheet, SheetForm } from "@/components/FormSheet";
import { plainAmount } from "@/features/money/amounts";
import { ExpenseForm } from "@/features/money/ExpenseSheet";
import { useMoney } from "@/features/money/useMoney";
import { putPhoto, usePhotos } from "@/features/photos/usePhotos";
import { usePlan } from "@/features/trips/useTrip";
import { ApiError, api, type Money, type Paper } from "@/lib/api";
import { errorMessage } from "@/lib/errors";
import { ulid } from "@/lib/ulid";

import { kindsOf, spentOf, type Kind } from "./draft";
import { EventForm } from "./EventForm";
import { Unsure } from "./Unsure";
import { ACCEPT, MAX_BYTES } from "./usePapers";

/** How long a paper is waited for: past it, the person writes what it says. */
const READ_FOR = 60_000;

/** Puts the file in kipitdocs, and waits until it is read. */
async function read(trip: string, file: File, signal: AbortSignal): Promise<Paper> {
  if (file.size > MAX_BYTES || !ACCEPT.split(",").includes(file.type)) throw new ApiError(400, "not a paper", "paper_refused");
  const { id } = await api.addPaper(trip, file, signal);
  for (const until = Date.now() + READ_FOR; ; ) {
    const paper = await api.paper(trip, id, signal);
    if (paper.status !== "waiting" || Date.now() > until) return paper;
    await new Promise((done) => setTimeout(done, 1000));
    signal.throwIfAborted();
  }
}

/** Adds a photo or file to the trip: kipitdocs keeps and reads it, and a person checks what it is and says before it is an
 * expense or in the plan. */
export function PaperSheet({ file, onClose }: { file: File; onClose: () => void }) {
  const { t } = useTranslation();
  const { id } = usePlan();
  const queries = useQueryClient();
  const [key] = useState(() => ulid());
  const paper = useQuery({
    queryKey: ["paper", key],
    queryFn: async ({ signal }) => {
      const got = await read(id, file, signal);
      void queries.invalidateQueries({ queryKey: ["trips", id, "papers"] }); // it is kept, whatever comes next
      return got;
    },
    retry: false,
    gcTime: 0,
    staleTime: Infinity,
  });
  const money = useMoney();
  const album = usePhotos(id);
  const photo = file.type.startsWith("image/") ? file : undefined;
  const ready = paper.data && !money.isPending && !album.isPending ? paper.data : undefined;
  return (
    <Sheet
      title={t(ready ? "papers.check" : "papers.add")}
      description={ready && t(ready.status === "read" ? "papers.checkHint" : "papers.unread")}
      className={ready && photo ? "md:data-[desktop=dialog]:max-w-3xl" : undefined}
      onClose={onClose}
    >
      {ready ? (
        <Check paper={ready} photo={photo} album={!!photo && !!album.data?.canAdd} money={money.data?.canAdd ? money.data : undefined} spendKey={key} onClose={onClose} />
      ) : (
        <div className="space-y-4 px-4 pb-6">
          <p className="truncate font-medium">{file.name}</p>
          {paper.error && !paper.isFetching ? (
            <>
              <p role="alert" className="text-sm text-destructive">
                {errorMessage(paper.error)}
              </p>
              {!(paper.error instanceof ApiError && paper.error.code === "paper_refused") && (
                <Button variant="outline" onClick={() => void paper.refetch()}>
                  {t("common.retry")}
                </Button>
              )}
            </>
          ) : (
            <p role="status" className="flex items-center gap-2 text-sm text-muted-foreground">
              <Spinner />
              {t("papers.reading")}
            </p>
          )}
        </div>
      )}
    </Sheet>
  );
}

/** What was read, for a person to check, as what it seems to be or as they say. One paper is one expense at most: spendKey. */
function Check({ paper, photo, album, money, spendKey, onClose }: { paper: Paper; photo?: File; /** Whether it may go to the trip's photos. */ album: boolean; money?: Money; spendKey: string; onClose: () => void }) {
  const { t } = useTranslation();
  const kinds = kindsOf(!!money, album);
  // Chosen once: the budget is read again meanwhile, and what the person chose stays.
  const [kind, setKind] = useState<Kind>(() => (paper.kind === "receipt" && money ? "expense" : paper.kind === "ticket" ? "event" : album ? "photo" : "paper"));
  const [whole, setWhole] = useState(false);
  const show = useCallback(
    (img: HTMLImageElement) => {
      const url = photo ? URL.createObjectURL(photo) : "";
      img.src = url;
      return () => URL.revokeObjectURL(url);
    },
    [photo],
  );
  return (
    <div className={photo && !whole ? "md:grid md:grid-cols-[17rem_1fr] md:items-start md:[&_[data-slot=responsive-sheet-footer]]:border-0 md:[&_[data-slot=responsive-sheet-footer]]:bg-transparent" : undefined}>
      {photo && (
        <div className={whole ? "px-4 pb-4" : "px-4 pb-4 md:pr-0"}>
          <button
            type="button"
            aria-expanded={whole}
            aria-label={t(whole ? "papers.smaller" : "papers.whole")}
            onClick={() => setWhole(!whole)}
            className="block w-full overflow-hidden rounded-lg border outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
          >
            <img ref={show} alt={t("papers.photo")} className={whole ? "w-full" : "h-36 w-full object-cover object-top md:h-auto md:max-h-[60svh]"} />
          </button>
        </div>
      )}
      <div className="min-w-0">
        <div className="px-4 pb-4">
          <Segmented value={kind} onValueChange={(v) => setKind(v as Kind)} aria-label={t("papers.check")} className="w-full">
            {kinds.map((k) => (
              <SegmentedItem key={k} value={k} className="flex-1">
                {t(`papers.as.${k}`)}
              </SegmentedItem>
            ))}
          </Segmented>
        </div>
        {kind === "expense" && money ? (
          <Spent paper={paper} money={money} spendKey={spendKey} onClose={onClose} />
        ) : kind === "event" ? (
          <EventForm paper={paper} money={money} spendKey={spendKey} onClose={onClose} />
        ) : kind === "photo" ? (
          <ToAlbum paper={paper} onClose={onClose} />
        ) : (
          <SheetForm submit={t("papers.done")} busy={false} onSubmit={onClose}>
            <p className="font-medium break-words">{paper.title}</p>
            <p className="text-sm text-muted-foreground">{t("papers.kept")}</p>
          </SheetForm>
        )}
      </div>
    </div>
  );
}

/** It goes to the trip's photos, and is no paper any more. */
function ToAlbum({ paper, onClose }: { paper: Paper; onClose: () => void }) {
  const { t } = useTranslation();
  const { id } = usePlan();
  const queries = useQueryClient();
  const move = useMutation({
    mutationFn: () => api.paperPhoto(id, paper.id),
    onSuccess: (photo) => {
      putPhoto(queries, id, photo);
      void queries.invalidateQueries({ queryKey: ["trips", id, "papers"] });
      toast.success(t("photos.added"));
      onClose();
    },
  });
  return (
    <SheetForm submit={t("photos.keep")} busy={move.isPending} onSubmit={() => move.mutate()}>
      <p className="text-sm text-muted-foreground">{t("photos.whoSees")}</p>
    </SheetForm>
  );
}

/** The expense a receipt makes. */
function Spent({ paper, money, spendKey, onClose }: { paper: Paper; money: Money; spendKey: string; onClose: () => void }) {
  const { t } = useTranslation();
  const { amount, note, date, other, unsure } = spentOf(paper, money.currency);
  return (
    <ExpenseForm
      money={money}
      submit={t("money.add")}
      onClose={onClose}
      draft={{
        amount,
        note,
        date,
        key: spendKey,
        amountHint: other ? (
          <Unsure>{t("papers.otherMoney", { amount: `${plainAmount(other.total, other.currency)} ${other.currency}`, currency: money.currency })}</Unsure>
        ) : (
          unsure.includes("total") && <Unsure />
        ),
        dateHint: date ? unsure.includes("date") && <Unsure /> : paper.receipt && <Unsure>{t("papers.noDate")}</Unsure>,
      }}
    />
  );
}
