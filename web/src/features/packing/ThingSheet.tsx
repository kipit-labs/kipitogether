import { Trash2 } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { FloatingSelect } from "@kipit-labs/kipitidy/floating-select";
import { ResponsiveSheetFooter } from "@kipit-labs/kipitidy/responsive-sheet";

import { FormSheet, Sheet } from "@/components/FormSheet";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type Thing } from "@/lib/api";

const NOBODY = "nobody"; // a select has no empty value

/** Says who brings something, or deletes it. */
export function ThingSheet({ thing, onClose }: { thing: Thing; onClose: () => void }) {
  const { t } = useTranslation();
  const plan = usePlan();
  const [person, setPerson] = useState(thing.person || NOBODY);
  const give = useChange(() => api.giveThing(plan.id, thing.id, person === NOBODY ? "" : person), onClose);
  const remove = useChange(() => api.deleteThing(plan.id, thing.id), onClose);
  const busy = give.isPending || remove.isPending;
  const del = (
    <Button variant="ghost" className="text-destructive sm:mr-auto" disabled={busy} onClick={() => remove.mutate()}>
      <Trash2 data-icon="inline-start" aria-hidden />
      {t("common.delete")}
    </Button>
  );
  if (!thing.shared)
    return (
      <Sheet title={thing.text} description={t("packing.eachHint")} onClose={onClose}>
        <ResponsiveSheetFooter>{del}</ResponsiveSheetFooter>
      </Sheet>
    );
  return (
    <FormSheet title={thing.text} submit={t("common.save")} busy={busy} onClose={onClose} onSubmit={() => (person === (thing.person || NOBODY) ? onClose() : give.mutate())} extra={del}>
      <FloatingSelect
        label={t("packing.who")}
        value={person}
        onValueChange={setPerson}
        options={[{ value: NOBODY, label: t("todos.nobody") }, ...plan.people.map(({ person: p }) => ({ value: p.id, label: p.guest ? t("guests.named", { name: p.name }) : p.name }))]}
      />
    </FormSheet>
  );
}
