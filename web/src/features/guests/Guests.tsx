import { useState } from "react";
import { useTranslation } from "react-i18next";
import { toast } from "sonner";
import { Button } from "@kipit-labs/kipitidy/button";
import { ConfirmDialog } from "@kipit-labs/kipitidy/confirm-dialog";
import { CopyField } from "@kipit-labs/kipitidy/copy-button";
import { FloatingInput } from "@kipit-labs/kipitidy/floating-input";
import { SettingsGroup } from "@kipit-labs/kipitidy/settings-group";

import { Sheet, SheetForm } from "@/components/FormSheet";
import { Face } from "@/features/trips/parts";
import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type Guest, type GuestLink } from "@/lib/api";
import { whereItIs } from "@/lib/dates";
import { useDates, useNow } from "@/lib/useDates";

/** Who is on the trip without an account, each with a link of their own, which its owners make and take back. */
export function Guests() {
  const { t } = useTranslation();
  const { id, name: trip, guests, owns } = usePlan();
  const [inviting, setInviting] = useState(false);
  const [made, setMade] = useState<GuestLink & { name: string }>();
  const renew = useChange(
    async (g: Guest) => ({ ...(await api.renewGuest(id, g.id)), name: g.name }),
    setMade,
  );
  const invite = useChange(async (name: string) => ({ ...(await api.inviteGuest(id, name)), name }), setMade);
  const remove = useChange((g: Guest) => api.removeGuest(id, g.id));
  if (!owns && guests.length === 0) return null;
  const close = () => {
    setInviting(false);
    setMade(undefined);
  };
  return (
    <>
      <SettingsGroup
        title={t("guests.title")}
        description={t("guests.hint")}
        actions={
          owns && (
            <Button size="sm" variant="outline" onClick={() => setInviting(true)}>
              {t("guests.invite")}
            </Button>
          )
        }
      >
        {guests.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t("guests.none")}</p>
        ) : (
          <ul aria-label={t("guests.title")} className="divide-y">
            {guests.map((g) => (
              <li key={g.id} className="flex flex-wrap items-center gap-3 py-2.5 first:pt-0 last:pb-0">
                <Face person={{ ...g, guest: true }} className="size-8" />
                <div className="min-w-32 flex-1">
                  <p className="text-sm font-medium break-words">{g.name}</p>
                  <Since guest={g} />
                </div>
                {owns && (
                  <span className="flex gap-2">
                    <ConfirmDialog
                      trigger={
                        <Button size="sm" variant="outline" disabled={renew.isPending} aria-label={t("guests.renewOf", { name: g.name })}>
                          {t("guests.renew")}
                        </Button>
                      }
                      title={t("guests.renewTitle", { name: g.name })}
                      description={t("guests.renewHint")}
                      confirmLabel={t("guests.renew")}
                      cancelLabel={t("common.cancel")}
                      onConfirm={() => renew.mutate(g)}
                    />
                    <ConfirmDialog
                      trigger={
                        <Button size="sm" variant="ghost" className="text-destructive" disabled={remove.isPending} aria-label={t("guests.removeOf", { name: g.name })}>
                          {t("guests.remove")}
                        </Button>
                      }
                      title={t("guests.removeTitle", { name: g.name })}
                      description={t("guests.removeHint")}
                      confirmLabel={t("guests.remove")}
                      cancelLabel={t("common.cancel")}
                      onConfirm={() => remove.mutate(g)}
                    />
                  </span>
                )}
              </li>
            ))}
          </ul>
        )}
      </SettingsGroup>
      {made ? (
        <Sheet title={t("guests.ready", { name: made.name })} onClose={close}>
          <Ready link={made.link} name={made.name} trip={trip} until={guests.find((g) => g.id === made.id)?.until} onDone={close} />
        </Sheet>
      ) : (
        inviting && (
          <Sheet title={t("guests.invite")} description={t("guests.inviteHint")} onClose={close}>
            <SheetForm submit={t("guests.make")} busy={invite.isPending} onSubmit={({ name }) => invite.mutate(name)}>
              <FloatingInput label={t("guests.name")} name="name" required maxLength={40} autoComplete="off" />
              <div className="grid grid-cols-2 gap-4 text-sm">
                {(["can", "never"] as const).map((what) => (
                  <div key={what}>
                    <p className="font-medium">{t(`guests.${what}`)}</p>
                    <ul className="list-disc space-y-0.5 pl-4 text-muted-foreground">
                      {([1, 2, 3] as const).map((n) => (
                        <li key={n}>{t(`guests.${what}${n}`)}</li>
                      ))}
                    </ul>
                  </div>
                ))}
              </div>
              <p className="text-sm text-muted-foreground">{t("guests.notes")}</p>
            </SheetForm>
          </Sheet>
        )
      )}
    </>
  );
}

/** When they last came, and until when they can. */
function Since({ guest }: { guest: Guest }) {
  const { t } = useTranslation();
  const { timeZone } = usePlan();
  const { day } = useDates();
  const { date } = useNow(timeZone);
  const short = (d: string) => day(d, { day: "numeric", month: "short" });
  return (
    <p className="text-sm text-muted-foreground">
      {guest.seenAt ? t("guests.seen", { day: short(whereItIs(timeZone, new Date(guest.seenAt)).date) }) : t("guests.unseen")}{" "}
      {t(guest.until < date ? "guests.ended" : "guests.until", { day: short(guest.until) })}
    </p>
  );
}

/** A link just made, the only time it is shown. */
function Ready({ link, name, trip, until, onDone }: { link: string; name: string; trip: string; until?: string; onDone: () => void }) {
  const { t } = useTranslation();
  const { day } = useDates();
  return (
    <div className="space-y-4 px-4 pb-4">
      <CopyField value={link} label={t("guests.copy")} onCopy={() => toast.success(t("guests.copied"))} />
      <p className="text-sm text-muted-foreground">
        {until && `${t("guests.works", { day: day(until, { day: "numeric", month: "long" }) })} `}
        {t("guests.secret", { name })}
      </p>
      <div className="flex flex-wrap gap-2">
        {"share" in navigator && (
          // Closing the phone's sheet rejects.
          <Button onClick={() => void navigator.share({ title: trip, url: link }).catch(() => {})}>{t("guests.share")}</Button>
        )}
        <Button variant="outline" onClick={onDone}>
          {t("guests.done")}
        </Button>
      </div>
    </div>
  );
}
