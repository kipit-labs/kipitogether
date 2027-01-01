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

/** A sheet, opened by being rendered. */
export function Sheet({ title, description, className, onClose, children }: {
  title: string;
  description?: string;
  className?: string;
  onClose: () => void;
  children: ReactNode;
}) {
  const { t } = useTranslation();
  return (
    <ResponsiveSheet open onOpenChange={(open) => !open && onClose()}>
      <ResponsiveSheetContent closeLabel={t("common.close")} className={className} {...(!description && { "aria-describedby": undefined })}>
        <ResponsiveSheetHeader>
          <ResponsiveSheetTitle>{title}</ResponsiveSheetTitle>
          {description && <ResponsiveSheetDescription>{description}</ResponsiveSheetDescription>}
        </ResponsiveSheetHeader>
        {children}
      </ResponsiveSheetContent>
    </ResponsiveSheet>
  );
}

export type SheetFormProps = {
  submit: string;
  busy: boolean;
  onSubmit: (fields: Record<string, string>) => void;
  extra?: ReactNode;
  children: ReactNode;
};

/** A form in a Sheet. onSubmit gets the fields by name; extra are more buttons beside the submit one. */
export function SheetForm({ submit, busy, onSubmit, extra, children }: SheetFormProps) {
  return (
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
  );
}

/** A form in a sheet of its own: its fields start over each time. */
export const FormSheet = ({ title, description, onClose, ...form }: SheetFormProps & { title: string; description?: string; onClose: () => void }) => (
  <Sheet title={title} description={description} onClose={onClose}>
    <SheetForm {...form} />
  </Sheet>
);
