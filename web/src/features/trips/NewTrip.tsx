import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { FloatingInput } from "@kipit-labs/kipitidy/floating-input";

import { FormSheet } from "@/components/FormSheet";
import { api } from "@/lib/api";

import { TripDates } from "./parts";
import { useChange } from "./useTrip";

/** Names a new trip, with its dates if they are known, then goes to it. */
export function NewTrip({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const add = useChange(api.addTrip, async ({ id }) => {
    await navigate(`/trips/${id}`);
    onClose();
  });
  return (
    <FormSheet
      title={t("trips.new")}
      description={t("trips.newHint")}
      submit={t("trips.create")}
      busy={add.isPending}
      onClose={onClose}
      onSubmit={({ name, starts, ends }) => add.mutate({ name, starts, ends, timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone })}
    >
      <FloatingInput label={t("trips.name")} name="name" required autoFocus maxLength={60} autoComplete="off" />
      <TripDates />
    </FormSheet>
  );
}
