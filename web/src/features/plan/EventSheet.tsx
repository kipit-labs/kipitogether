import { Trash2 } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { CheckboxField } from "@kipit-labs/kipitidy/checkbox-field";
import { ConfirmDialog } from "@kipit-labs/kipitidy/confirm-dialog";
import { FloatingInput } from "@kipit-labs/kipitidy/floating-input";
import { FloatingSelect } from "@kipit-labs/kipitidy/floating-select";
import { FloatingTextarea } from "@kipit-labs/kipitidy/floating-textarea";

import { FormSheet } from "@/components/FormSheet";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type EventEdit, type TripEvent } from "@/lib/api";
import { dayCount } from "@/lib/dates";

import { useDayName } from "./useDayName";

/** What the sheet is for: an event to change, or a new one on a day, named already or not; day 0 is an idea. */
export type Editing = TripEvent | { day: number; title?: string };

/** Adds an event or an idea, or changes one: from an idea to an event by giving it a day. */
export function EventSheet({ editing, onClose }: { editing: Editing; onClose: () => void }) {
  const { t } = useTranslation();
  const plan = usePlan();
  const dayName = useDayName();
  const was = "id" in editing ? editing : undefined;
  const [day, setDay] = useState(editing.day);
  const [starts, setStarts] = useState(was?.starts ?? "");
  const [tell, setTell] = useState(false);
  const save = useChange(async (e: EventEdit) => (was ? api.editEvent(plan.id, was.id, e) : api.addEvent(plan.id, e)), onClose);
  const remove = useChange(() => api.deleteEvent(plan.id, was!.id), onClose);
  // Without dates, one more day than those with something.
  const days = Array.from({ length: dayCount(plan, plan.events) + (plan.starts ? 0 : 1) }, (_, i) => i + 1);
  // Saved over the version now on screen: after a refusal (changed_since) the page has the newer one, and saving again
  // keeps this one.
  const version = plan.events.find((e) => e.id === was?.id)?.version ?? was?.version ?? 0;
  return (
    <FormSheet
      title={was ? t(was.day ? "plan.editEvent" : "plan.editIdea") : t(editing.day ? "plan.newEvent" : "plan.newIdea")}
      submit={t(was ? "common.save" : "common.add")}
      busy={save.isPending || remove.isPending}
      onClose={onClose}
      onSubmit={({ title, note, place, ends = "" }) => save.mutate({ title, note, place, day, starts, ends: starts && ends, version, tell })}
      extra={
        was && (
          <ConfirmDialog
            trigger={
              <Button variant="ghost" className="text-destructive sm:mr-auto">
                <Trash2 data-icon="inline-start" aria-hidden />
                {t("common.delete")}
              </Button>
            }
            title={t("common.deleteTitle", { name: was.title })}
            description={t("plan.deleteHint")}
            confirmLabel={t("common.delete")}
            cancelLabel={t("common.cancel")}
            onConfirm={() => remove.mutate()}
          />
        )
      }
    >
      <FloatingInput label={t("plan.what")} name="title" required autoFocus={!was} maxLength={120} defaultValue={editing.title} autoComplete="off" />
      <FloatingSelect
        label={t("plan.day")}
        value={String(day)}
        onValueChange={(v) => setDay(Number(v))}
        options={[{ value: "0", label: t("plan.anIdea") }, ...days.map((n) => ({ value: String(n), label: dayName(n) }))]}
      />
      {day > 0 && (
        <div className="grid grid-cols-2 gap-3">
          <FloatingInput type="time" label={t("plan.starts")} value={starts} onChange={(e) => setStarts(e.target.value)} />
          <FloatingInput type="time" label={t("plan.ends")} name="ends" defaultValue={was?.ends} disabled={!starts} />
        </div>
      )}
      <FloatingInput label={t("plan.place")} name="place" maxLength={200} defaultValue={was?.place} autoComplete="off" />
      <FloatingTextarea label={t("plan.note")} name="note" maxLength={2000} defaultValue={was?.note} />
      {was && day > 0 && plan.members.length > 1 && (
        <CheckboxField label={t("plan.tell")} description={t("plan.tellHint")} checked={tell} onCheckedChange={setTell} />
      )}
    </FormSheet>
  );
}
