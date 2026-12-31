import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { ConfirmDialog } from "@kipit-labs/kipitidy/confirm-dialog";
import { FloatingInput } from "@kipit-labs/kipitidy/floating-input";
import { SettingRow, SettingsGroup } from "@kipit-labs/kipitidy/settings-group";
import { PageBody } from "@kipit-labs/kipitidy/top-bar";

import { FormSheet } from "@/components/FormSheet";
import { TopBar } from "@/features/layout/TopBar";
import { api, type NewTrip } from "@/lib/api";
import { useMe } from "@/lib/auth";
import { useDates } from "@/lib/useDates";

import { TripDates } from "./parts";
import { useChange, usePlan } from "./useTrip";

/** The time zones to pick from, the one here first. */
const zones = () => [...new Set([Intl.DateTimeFormat().resolvedOptions().timeZone, ...Intl.supportedValuesOf("timeZone")])];

/** A trip's name, dates and time zone, leaving it, and for its owners archiving and deleting it. */
export function TripSettings() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const me = useMe();
  const plan = usePlan();
  const { range } = useDates();
  const [editing, setEditing] = useState<"name" | "dates" | "timeZone">();
  const edit = useChange((change: Partial<NewTrip> & { archived?: boolean }) => api.editTrip(plan.id, change), () => setEditing(undefined));
  const out = () => navigate("/", { replace: true });
  const leave = useChange(() => api.removeMember(plan.id, me.id), out);
  const destroy = useChange(() => api.deleteTrip(plan.id), out);
  const change = (what: "name" | "dates" | "timeZone") => (
    <Button variant="outline" aria-label={t(`settings.change.${what}`)} onClick={() => setEditing(what)}>
      {t("common.change")}
    </Button>
  );
  return (
    <>
      <TopBar crumbs={[{ label: plan.name, link: <Link to={plan.base} /> }, { label: t("nav.settings") }]} />
      <PageBody className="max-w-3xl space-y-8">
        <SettingsGroup>
          <SettingRow label={t("trips.name")} value={plan.name}>
            {plan.owns && change("name")}
          </SettingRow>
          <SettingRow label={t("trips.dates")} value={plan.starts ? range(plan) : t("trips.noDates")} hint={t("trips.datesHint")}>
            {plan.canEdit && change("dates")}
          </SettingRow>
          <SettingRow label={t("trips.timeZone")} value={plan.timeZone.replaceAll("_", " ") || t("trips.noTimeZone")} hint={t("trips.timeZoneHint")}>
            {plan.canEdit && change("timeZone")}
          </SettingRow>
        </SettingsGroup>
        {(plan.owns || plan.members.length > 1) && (
          <SettingsGroup>
            {plan.owns && (
              <SettingRow label={t("trips.archive")} hint={t("trips.archiveHint")}>
                <Button variant="outline" loading={edit.isPending && !editing} onClick={() => edit.mutate({ archived: !plan.archivedAt })}>
                  {t(plan.archivedAt ? "trips.unarchive" : "trips.archive")}
                </Button>
              </SettingRow>
            )}
            {plan.members.length > 1 && (
              <SettingRow label={t("trips.leave")} hint={t("trips.leaveHint")}>
                <ConfirmDialog
                  trigger={
                    <Button variant="outline" loading={leave.isPending}>
                      {t("trips.leave")}
                    </Button>
                  }
                  title={t("trips.leaveTitle", { name: plan.name })}
                  description={t("trips.leaveHint")}
                  confirmLabel={t("trips.leave")}
                  cancelLabel={t("common.cancel")}
                  onConfirm={() => leave.mutate()}
                />
              </SettingRow>
            )}
            {plan.owns && (
              <SettingRow label={t("trips.delete")} hint={t("trips.deleteShort")}>
                <ConfirmDialog
                  trigger={
                    <Button variant="destructive" loading={destroy.isPending}>
                      {t("trips.delete")}
                    </Button>
                  }
                  title={t("common.deleteTitle", { name: plan.name })}
                  description={t("trips.deleteHint")}
                  confirmLabel={t("trips.delete")}
                  cancelLabel={t("common.cancel")}
                  typeToConfirm={plan.name}
                  typeToConfirmLabel={t("trips.typeName", { name: plan.name })}
                  onConfirm={() => destroy.mutate()}
                />
              </SettingRow>
            )}
          </SettingsGroup>
        )}
      </PageBody>
      {editing && (
        <FormSheet
          title={t(`settings.change.${editing}`)}
          submit={t("common.save")}
          busy={edit.isPending}
          onClose={() => setEditing(undefined)}
          onSubmit={(fields) => edit.mutate(fields)}
        >
          {editing === "name" && <FloatingInput label={t("trips.name")} name="name" required autoFocus maxLength={60} defaultValue={plan.name} autoComplete="off" />}
          {editing === "dates" && <TripDates starts={plan.starts} ends={plan.ends} />}
          {editing === "timeZone" && (
            <>
              <FloatingInput label={t("trips.timeZone")} name="timeZone" required list="time-zones" defaultValue={plan.timeZone} autoComplete="off" spellCheck={false} />
              <datalist id="time-zones">
                {zones().map((z) => (
                  <option key={z} value={z} />
                ))}
              </datalist>
            </>
          )}
        </FormSheet>
      )}
    </>
  );
}
