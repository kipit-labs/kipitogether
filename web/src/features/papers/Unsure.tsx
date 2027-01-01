import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

/** Says to check a field: its value was a guess, or as children say. */
export function Unsure({ children }: { children?: ReactNode }) {
  const { t } = useTranslation();
  return <span className="font-medium text-warning">{children ?? t("papers.unsure")}</span>;
}
