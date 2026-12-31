import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import {
  ResponsiveSheet,
  ResponsiveSheetContent,
  ResponsiveSheetDescription,
  ResponsiveSheetFooter,
  ResponsiveSheetHeader,
  ResponsiveSheetTitle,
} from "@kipit-labs/kipitidy/responsive-sheet";

/** A form in a sheet, opened by being rendered: its fields start over each time. onSubmit gets the fields by name; extra
 * are more buttons beside the submit one. */
export function FormSheet({ title, description, submit, busy, onSubmit, onClose, extra, children }: {
  title: string;
  description?: string;
  submit: string;
  busy: boolean;
  onSubmit: (fields: Record<string, string>) => void;
  onClose: () => void;
  extra?: ReactNode;
  children: ReactNode;
}) {
  const { t } = useTranslation();
  return (
    <ResponsiveSheet open onOpenChange={(open) => !open && onClose()}>
      <ResponsiveSheetContent closeLabel={t("common.close")} {...(!description && { "aria-describedby": undefined })}>
        <ResponsiveSheetHeader>
          <ResponsiveSheetTitle>{title}</ResponsiveSheetTitle>
          {description && <ResponsiveSheetDescription>{description}</ResponsiveSheetDescription>}
        </ResponsiveSheetHeader>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (!busy) onSubmit(Object.fromEntries([...new FormData(e.currentTarget)].map(([k, v]) => [k, String(v)])));
          }}
        >
          <div className="space-y-4 px-4 pb-4">{children}</div>
          <ResponsiveSheetFooter>
            {extra}
            <Button type="submit" loading={busy}>
              {submit}
            </Button>
          </ResponsiveSheetFooter>
        </form>
      </ResponsiveSheetContent>
    </ResponsiveSheet>
  );
}
