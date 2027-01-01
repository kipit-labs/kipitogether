import type { UseMutationResult } from "@tanstack/react-query";
import { Ellipsis, Undo2 } from "lucide-react";
import { type ReactNode, useId } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { Checkbox } from "@kipit-labs/kipitidy/checkbox";
import { cn } from "cn";

import type { GuestThing } from "@/lib/api";

type Change = UseMutationResult<unknown, Error, boolean>;

/** Something to bring, as the person has it: to tick once in the bag, and to take when nobody brings it. Count is how many
 * are on the trip; onEdit gives editors its sheet. */
export function ThingRow({ thing, face, count, canPack, pack, bring, onEdit }: {
  thing: GuestThing;
  face?: ReactNode;
  count: number;
  canPack: boolean;
  pack: Change;
  bring: Change;
  onEdit?: () => void;
}) {
  const { t } = useTranslation();
  const id = useId();
  const { text: name, shared, by, mine } = thing;
  const packed = pack.isPending ? pack.variables : thing.packed;
  const who = (
    <>
      {face}
      <span className="max-w-24 truncate">{mine ? t("packing.you") : by}</span>
    </>
  );
  return (
    <li className="flex min-h-12 items-center gap-3 py-1.5">
      <Checkbox id={id} checked={packed} disabled={pack.isPending || !canPack} onCheckedChange={(v) => pack.mutate(v === true)} />
      <label htmlFor={id} className={cn("min-w-0 flex-1 break-words", packed && "text-muted-foreground line-through")}>
        {name}
      </label>
      {!shared && <span className="shrink-0 text-sm text-muted-foreground">{t("packing.packed", { n: thing.count, count })}</span>}
      {shared && !by && (
        <Button variant="outline" size="sm" disabled={bring.isPending} aria-label={t("packing.bringOf", { name })} onClick={() => bring.mutate(true)}>
          {t("packing.bring")}
        </Button>
      )}
      {by && onEdit && (
        <Button variant="outline" size="sm" aria-label={t("packing.broughtBy", { name, who: mine ? t("packing.you") : by })} onClick={onEdit}>
          {who}
        </Button>
      )}
      {by && !onEdit && <span className="flex shrink-0 items-center gap-1.5 text-sm">{who}</span>}
      {mine && !onEdit && (
        <Button variant="ghost" size="icon-sm" className="text-muted-foreground" disabled={bring.isPending} aria-label={t("packing.giveBack", { name })} onClick={() => bring.mutate(false)}>
          <Undo2 />
        </Button>
      )}
      {!by && onEdit && (
        <Button variant="ghost" size="icon-sm" className="text-muted-foreground" aria-label={t("common.edit", { name })} onClick={onEdit}>
          <Ellipsis />
        </Button>
      )}
    </li>
  );
}
