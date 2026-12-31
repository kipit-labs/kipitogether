import { ExternalLink, FileText, Plus } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { FileDropOverlay } from "@kipit-labs/kipitidy/file-picker";
import { Section } from "@kipit-labs/kipitidy/section";

import { Unread } from "@/components/Unread";

import { usePapers } from "./usePapers";

const SHOWN = 5;

/** The trip's tickets and other papers in kipitdocs, the last added first; a file dropped on it is one more. Nothing
 * without a kipitdocs the person may use, nor while it is asked. */
export function Papers({ canAdd, onPick, onFile }: { canAdd: boolean; onPick: () => void; onFile: (file: File) => void }) {
  const { t } = useTranslation();
  const { data, error, isFetching, refetch } = usePapers();
  if (!data)
    return <Unread title={t("papers.title")} signInHint={t("papers.signInHint")} error={error} retrying={isFetching} onRetry={() => void refetch()} />;
  const link = "flex items-center gap-1 text-sm text-muted-foreground underline-offset-4 hover:underline";
  return (
    <FileDropOverlay title={t("papers.drop")} disabled={!canAdd} onFiles={([file]) => file && onFile(file)}>
      <Section
        role="region"
        aria-label={t("papers.title")}
        title={t("papers.title")}
        actions={
          <a href={data.url} target="_blank" rel="noreferrer" className={link}>
            kipitdocs
            <ExternalLink className="size-3.5" aria-hidden />
          </a>
        }
      >
        {data.documents.length === 0 ? (
          <p className="text-sm text-muted-foreground">{t("papers.empty")}</p>
        ) : (
          <ul aria-label={t("papers.title")} className="space-y-2">
            {data.documents.slice(0, SHOWN).map((p) => (
              <li key={p.id}>
                <PaperLink url={data.url} id={p.id} label={p.title} />
              </li>
            ))}
          </ul>
        )}
        {(data.more || data.documents.length > SHOWN) && (
          <a href={data.url} target="_blank" rel="noreferrer" className={link}>
            {t("papers.all")}
          </a>
        )}
        {canAdd && (
          <Button variant="outline" className="w-full" onClick={onPick}>
            <Plus data-icon="inline-start" aria-hidden />
            {t("papers.add")}
          </Button>
        )}
      </Section>
    </FileDropOverlay>
  );
}

/** Opens a paper in kipitdocs. */
export const PaperLink = ({ url, id, label }: { url: string; id: string; label: string }) => (
  <a
    href={`${url}/documents/${encodeURIComponent(id)}`}
    target="_blank"
    rel="noreferrer"
    className="inline-flex max-w-full items-center gap-1.5 text-sm underline-offset-4 hover:underline"
  >
    <FileText className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />
    <span className="truncate">{label}</span>
  </a>
);
