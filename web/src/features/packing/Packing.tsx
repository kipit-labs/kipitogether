import { Plus } from "lucide-react";
import { useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { FloatingInput } from "@kipit-labs/kipitidy/floating-input";
import { Section } from "@kipit-labs/kipitidy/section";
import { Segmented, SegmentedItem } from "@kipit-labs/kipitidy/segmented";
import { PageBody } from "@kipit-labs/kipitidy/top-bar";

import { TopBar } from "@/features/layout/TopBar";
import { Face } from "@/features/trips/parts";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type Thing } from "@/lib/api";
import { useMe } from "@/lib/auth";

import { ThingRow } from "./ThingRow";
import { ThingSheet } from "./ThingSheet";

/** Between the to-dos and what to bring. */
export function TodoTabs({ on }: { on: "todos" | "packing" }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { base } = usePlan();
  return (
    <Segmented value={on} onValueChange={(v) => navigate(v === "packing" ? `${base}/to-dos/packing` : `${base}/to-dos`)} aria-label={t("packing.show")} className="w-full sm:w-fit">
      {(["todos", "packing"] as const).map((v) => (
        <SegmentedItem key={v} value={v} className="flex-1">
          {t(`packing.tab.${v}`)}
        </SegmentedItem>
      ))}
    </Segmented>
  );
}

/** What to bring: one for the group, by someone, or one each. */
export function Packing() {
  const { t } = useTranslation();
  const plan = usePlan();
  const [editing, setEditing] = useState<Thing>();
  const shared = plan.packing.filter((x) => x.shared);
  const free = shared.filter((x) => !x.person).length;
  return (
    <>
      <TopBar crumbs={[{ label: plan.name, link: <Link to={plan.base} /> }, { label: t("packing.title") }]} />
      <PageBody>
        <TodoTabs on="packing" />
        <div className="grid grid-cols-1 items-start gap-4 lg:grid-cols-2">
          <Things shared title={t("packing.shared")} hint={`${t("packing.sharedHint")} ${free > 0 ? t("packing.free", { count: free }) : ""}`} onEdit={setEditing} />
          <Things title={t("packing.each")} hint={t("packing.eachHint")} onEdit={setEditing} />
        </div>
      </PageBody>
      {editing && <ThingSheet thing={editing} onClose={() => setEditing(undefined)} />}
    </>
  );
}

function Things({ shared = false, title, hint, onEdit }: { shared?: boolean; title: string; hint: string; onEdit: (thing: Thing) => void }) {
  const { t } = useTranslation();
  const plan = usePlan();
  const things = plan.packing.filter((x) => x.shared === shared);
  const form = useRef<HTMLFormElement>(null);
  const add = useChange(
    (text: string) => api.addThing(plan.id, { text, shared }),
    () => form.current?.reset(),
  );
  return (
    <Section title={title} description={hint}>
      {things.length > 0 && (
        <ul aria-label={title} className="divide-y">
          {things.map((x) => (
            <Row key={x.id} thing={x} onEdit={plan.canEdit ? () => onEdit(x) : undefined} />
          ))}
        </ul>
      )}
      {things.length === 0 && !plan.canEdit && <p className="text-sm">{t("packing.empty")}</p>}
      {plan.canEdit && (
        <form
          ref={form}
          className="flex items-center gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            if (!add.isPending) add.mutate(String(new FormData(e.currentTarget).get("text")));
          }}
        >
          <div className="min-w-0 flex-1">
            <FloatingInput label={t(shared ? "packing.addShared" : "packing.addEach")} name="text" required maxLength={120} autoComplete="off" />
          </div>
          <Button type="submit" variant="outline" size="icon" loading={add.isPending} aria-label={`${t("common.add")}: ${title}`}>
            <Plus />
          </Button>
        </form>
      )}
    </Section>
  );
}

function Row({ thing, onEdit }: { thing: Thing; onEdit?: () => void }) {
  const me = useMe();
  const plan = usePlan();
  const pack = useChange((v: boolean) => api.packThing(plan.id, thing.id, v));
  const bring = useChange((v: boolean) => api.bringThing(plan.id, thing.id, v));
  const person = plan.people.find((m) => m.person.id === thing.person)?.person;
  const mine = thing.person === me.id;
  return (
    <ThingRow
      thing={{ ...thing, by: person?.name ?? "", mine, packed: inBag(thing, me.id), count: thing.packed.length }}
      face={person && <Face person={person} className="size-5" />}
      count={plan.people.length}
      canPack={!thing.shared || mine || (plan.canEdit && !!person)}
      pack={pack}
      bring={bring}
      onEdit={onEdit}
    />
  );
}

/** Whether what is shared is packed, or the person's own of what everyone brings. */
const inBag = (x: Thing, me: string) => (x.shared ? x.packed.length > 0 : x.packed.includes(me));

/** On the overview: what nobody brings yet, and what the person still has to pack. */
export function ToBring() {
  const { t } = useTranslation();
  const me = useMe();
  const { packing, base } = usePlan();
  if (packing.length === 0) return null;
  const free = packing.filter((x) => x.shared && !x.person);
  const left = packing.filter((x) => (!x.shared || x.person === me.id) && !inBag(x, me.id));
  const names = (things: Thing[]) => things.map((x) => x.text).join(", ");
  return (
    <Section
      title={t("packing.title")}
      actions={
        <Link to={`${base}/to-dos/packing`} className="text-sm text-muted-foreground underline-offset-4 hover:underline">
          {t("packing.open")}
        </Link>
      }
    >
      <dl className="space-y-3">
        {free.length > 0 && (
          <div>
            <dt className="font-medium">{t("packing.nobody")}</dt>
            <dd className="text-sm break-words text-muted-foreground">{names(free)}</dd>
          </div>
        )}
        <div>
          <dt className="font-medium">{t("packing.left")}</dt>
          <dd className="text-sm break-words text-muted-foreground">{names(left) || t("packing.ready")}</dd>
        </div>
      </dl>
    </Section>
  );
}
