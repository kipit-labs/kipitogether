import { ExternalLink, Plus } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { Section } from "@kipit-labs/kipitidy/section";

import { Unread } from "@/components/Unread";
import type { Money } from "@/lib/api";

import { formatAmount } from "./amounts";
import { useMoney } from "./useMoney";

/** The trip's money in kipitspend. Nothing without a kipitspend the person may use, nor while it is asked: the page never
 * waits for it. */
export function Budget({ onAdd }: { onAdd: () => void }) {
  const { t } = useTranslation();
  const { data, error, isFetching, refetch } = useMoney();
  if (data) return <Card money={data} onAdd={onAdd} />;
  return <Unread title={t("money.title")} signInHint={t("money.signInHint")} error={error} retrying={isFetching} onRetry={() => void refetch()} />;
}

function Card({ money, onAdd }: { money: Money; onAdd: () => void }) {
  const { t, i18n } = useTranslation();
  const show = (amount: number) => formatAmount(amount, money.currency, i18n.language);
  const { budget, spent } = money;
  const balance = money.members.find((m) => m.me)?.balance ?? 0;
  return (
    <Section
      role="region"
      aria-label={t("money.title")}
      title={t("money.title")}
      actions={
        <a
          href={money.url}
          target="_blank"
          rel="noreferrer"
          className="flex items-center gap-1 text-sm text-muted-foreground underline-offset-4 hover:underline"
        >
          kipitspend
          <ExternalLink className="size-3.5" aria-hidden />
        </a>
      }
    >
      {budget > 0 ? (
        <>
          <p className="flex flex-wrap items-baseline justify-between gap-x-3 tabular-nums">
            <span>
              <span className="font-heading text-2xl font-semibold">{show(Math.abs(budget - spent))}</span>{" "}
              <span className="text-muted-foreground">{t(spent > budget ? "money.over" : "money.left")}</span>
            </span>
            <span className="text-sm text-muted-foreground">{t("money.spentOf", { spent: show(spent), budget: show(budget) })}</span>
          </p>
          {/* Said in words above. */}
          <div aria-hidden className="h-2 overflow-hidden rounded-full bg-muted">
            <div className={spent > budget ? "h-full bg-destructive" : "h-full bg-primary"} style={{ width: `${Math.min(100, (spent / budget) * 100)}%` }} />
          </div>
        </>
      ) : spent > 0 ? (
        <p className="tabular-nums">
          <span className="font-heading text-2xl font-semibold">{show(spent)}</span> <span className="text-muted-foreground">{t("money.spent")}</span>
        </p>
      ) : (
        <p className="text-sm text-muted-foreground">{t("money.empty")}</p>
      )}
      {balance !== 0 && <p className="text-sm tabular-nums">{t(balance > 0 ? "money.owed" : "money.owe", { amount: show(Math.abs(balance)) })}</p>}
      {money.canAdd && (
        <Button variant="outline" className="w-full" onClick={onAdd}>
          <Plus data-icon="inline-start" aria-hidden />
          {t("money.add")}
        </Button>
      )}
    </Section>
  );
}
