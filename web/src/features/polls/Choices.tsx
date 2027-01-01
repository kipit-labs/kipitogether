import { type FormEvent, type ReactNode, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { AvatarGroup } from "@kipit-labs/kipitidy/avatar";
import { Button } from "@kipit-labs/kipitidy/button";
import { Checkbox } from "@kipit-labs/kipitidy/checkbox";
import { CheckboxField } from "@kipit-labs/kipitidy/checkbox-field";
import { cn } from "cn";

import { Face } from "@/features/trips/parts";
import { type Answer, api, type Person, type Poll } from "@/lib/api";
import { useChange, usePlan } from "@/features/trips/useTrip";

import { picking } from "./state";

export type Choice = {
  id: string;
  text: string;
  mine?: Answer | "";
  yes: number;
  /** Who picked it, when that is for the person to see. */
  people?: Person[];
  /** It stands out: picked the most, or chosen. */
  marked?: boolean;
  /** What is beside it. */
  extra?: ReactNode;
};

/** A poll's choices, to pick those that suit one: each pick is sent at once. Without onAnswer they only show. */
export function Choices({ label, choices, count, sending, onAnswer }: {
  label: string;
  choices: Choice[];
  /** How many people there are. */
  count: number;
  /** What is being sent, until the page has it. */
  sending?: Record<string, Answer>;
  onAnswer?: (answers: Record<string, Answer>) => void;
}) {
  const { t } = useTranslation();
  const id = useId();
  return (
    <div className="space-y-3">
      <ul aria-label={label} className="space-y-3">
        {choices.map((c) => (
          <li key={c.id} aria-label={c.text} className={cn("flex items-center gap-3 rounded-xl border bg-card p-4", c.marked && "border-foreground/40")}>
            <Checkbox
              id={id + c.id}
              checked={(sending?.[c.id] ?? c.mine) === "yes"}
              disabled={!onAnswer || !!sending}
              onCheckedChange={(v) => onAnswer?.(picking(choices, c.id, v === true))}
            />
            <div className="min-w-0 flex-1 space-y-2">
              <div className="flex items-baseline justify-between gap-3">
                <label htmlFor={id + c.id} className="min-w-0 font-medium break-words">
                  {c.text}
                </label>
                <span className="shrink-0 text-sm text-muted-foreground tabular-nums">{t("polls.of", { n: c.yes, count })}</span>
              </div>
              <div aria-hidden className="h-1.5 overflow-hidden rounded-full bg-muted">
                <div className="h-full rounded-full bg-primary" style={{ width: `${(100 * c.yes) / Math.max(1, count)}%` }} />
              </div>
              {c.people && (c.people.length ? <Pickers people={c.people} /> : <p className="text-sm text-muted-foreground">{t("polls.nobodyYet")}</p>)}
            </div>
            {c.extra}
          </li>
        ))}
      </ul>
      {onAnswer && choices.some((c) => c.mine !== "no") && (
        <Button variant="outline" size="sm" disabled={!!sending} onClick={() => onAnswer(Object.fromEntries(choices.map((c) => [c.id, "no"])))}>
          {t("polls.noneSuits")}
        </Button>
      )}
    </div>
  );
}

const Pickers = ({ people }: { people: Person[] }) => (
  <AvatarGroup>
    {people.map((p) => (
      <Face key={p.id} person={p} />
    ))}
  </AvatarGroup>
);

/** A poll's choices where it goes once answered: all picked, then sent. */
export function PickForm({ poll }: { poll: Poll }) {
  const { t } = useTranslation();
  const { id } = usePlan();
  const [picked, setPicked] = useState<string[]>([]);
  const answer = useChange(() => api.answer(id, poll.id, Object.fromEntries(poll.options.map((o) => [o.id, picked.includes(o.id) ? "yes" : "no"] as const))));
  return (
    <form
      aria-label={poll.question}
      className="space-y-3"
      onSubmit={(e: FormEvent) => {
        e.preventDefault();
        if (!answer.isPending) answer.mutate();
      }}
    >
      {poll.options.map((o) => (
        <CheckboxField
          key={o.id}
          label={o.text}
          checked={picked.includes(o.id)}
          onCheckedChange={(v) => setPicked(v ? [...picked, o.id] : picked.filter((p) => p !== o.id))}
        />
      ))}
      <Button type="submit" variant="outline" className="w-full" loading={answer.isPending}>
        {t(picked.length ? "polls.answer" : "polls.noneSuits")}
      </Button>
    </form>
  );
}
