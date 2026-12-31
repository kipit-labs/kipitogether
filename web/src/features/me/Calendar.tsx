import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CalendarPlus } from "lucide-react";
import { useTranslation } from "react-i18next";
import { toast } from "sonner";
import { Button } from "@kipit-labs/kipitidy/button";
import { ConfirmDialog } from "@kipit-labs/kipitidy/confirm-dialog";
import { CopyField } from "@kipit-labs/kipitidy/copy-button";
import { Loading } from "@kipit-labs/kipitidy/loading";
import {
  ResponsiveSheet,
  ResponsiveSheetContent,
  ResponsiveSheetDescription,
  ResponsiveSheetHeader,
  ResponsiveSheetTitle,
} from "@kipit-labs/kipitidy/responsive-sheet";

import { api } from "@/lib/api";

/** The person's calendar link in a sheet, from a trip's plan. */
export function CalendarSheet({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  return (
    <ResponsiveSheet open onOpenChange={(open) => !open && onClose()}>
      <ResponsiveSheetContent closeLabel={t("common.close")}>
        <ResponsiveSheetHeader>
          <ResponsiveSheetTitle>{t("calendar.title")}</ResponsiveSheetTitle>
          <ResponsiveSheetDescription>{t("calendar.hint")}</ResponsiveSheetDescription>
        </ResponsiveSheetHeader>
        <div className="px-4 pb-4">
          <CalendarLink />
        </div>
      </ResponsiveSheetContent>
    </ResponsiveSheet>
  );
}

/** Makes the secret link a calendar app follows, opens it there, and takes it back. */
export function CalendarLink() {
  const { t } = useTranslation();
  const client = useQueryClient();
  const queryKey = ["calendar"];
  const link = useQuery({ queryKey, queryFn: api.calendar }).data?.link;
  const make = useMutation({ mutationFn: api.makeCalendar, onSuccess: (made) => client.setQueryData(queryKey, made) });
  const remove = useMutation({ mutationFn: api.removeCalendar, onSuccess: () => client.setQueryData(queryKey, { link: "" }) });
  if (link === undefined) return <Loading />;
  if (!link)
    return (
      <Button variant="outline" loading={make.isPending} onClick={() => make.mutate()}>
        <CalendarPlus data-icon="inline-start" aria-hidden />
        {t("calendar.make")}
      </Button>
    );
  return (
    <div className="space-y-3">
      <CopyField value={link} label={t("calendar.copy")} onCopy={() => toast.success(t("calendar.copied"))} />
      <p className="text-sm text-muted-foreground">{t("calendar.secret")}</p>
      <div className="flex flex-wrap gap-2">
        <Button asChild>
          <a href={link.replace(/^https?:/, "webcal:")}>{t("calendar.open")}</a>
        </Button>
        <Button variant="outline" loading={make.isPending} onClick={() => make.mutate()}>
          {t("calendar.renew")}
        </Button>
        <ConfirmDialog
          trigger={
            <Button variant="ghost" loading={remove.isPending}>
              {t("calendar.remove")}
            </Button>
          }
          title={t("calendar.removeTitle")}
          description={t("calendar.removeHint")}
          confirmLabel={t("calendar.remove")}
          cancelLabel={t("common.cancel")}
          onConfirm={() => remove.mutate()}
        />
      </div>
    </div>
  );
}
