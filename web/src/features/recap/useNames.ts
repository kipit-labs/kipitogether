import { useTranslation } from "react-i18next";

/** Names as people say them: "Alex, Inès and Tom". */
export function useNames() {
  const { i18n } = useTranslation();
  return (names: string[]) => new Intl.ListFormat(i18n.language === "fr" ? "fr-FR" : "en-GB", { type: "conjunction" }).format(names);
}
