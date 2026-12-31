import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";
import { Section } from "@kipit-labs/kipitidy/section";

import { usePlan } from "@/features/trips/useTrip";
import { ApiError } from "@/lib/api";
import { errorMessage } from "@/lib/errors";

/** Another app's card on a trip when that app can't be read: what to do about it, or nothing when there is nothing to do. */
export function Unread({ title, signInHint, error, retrying, onRetry }: {
  title: string;
  signInHint: string;
  error: Error | null;
  retrying: boolean;
  onRetry: () => void;
}) {
  const { t } = useTranslation();
  const { base } = usePlan();
  if (!(error instanceof ApiError)) return null; // no signal: the page says so
  if (error.code === "kipitid_session_over")
    return (
      <Section role="region" aria-label={title} title={title}>
        <p className="text-sm text-muted-foreground">{signInHint}</p>
        <Button asChild variant="outline">
          <a href={`/api/auth/oidc/start?${new URLSearchParams({ prompt: "login", next: base })}`}>{t("common.signInAgain")}</a>
        </Button>
      </Section>
    );
  if (error.code !== "app_away") return null;
  return (
    <Section role="region" aria-label={title} title={title}>
      <p className="text-sm text-muted-foreground">{errorMessage(error)}</p>
      <Button variant="outline" loading={retrying} onClick={onRetry}>
        {t("common.retry")}
      </Button>
    </Section>
  );
}
