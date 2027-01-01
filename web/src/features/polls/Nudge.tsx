import { Bell } from "lucide-react";
import { useTranslation } from "react-i18next";
import { toast } from "sonner";
import { Button } from "@kipit-labs/kipitidy/button";

import { useChange, usePlan } from "@/features/trips/useTrip";
import { api, type Poll } from "@/lib/api";
import { useMe } from "@/lib/auth";

import { canNudge, missing } from "./state";

/** Reminds those who haven't answered, once a day; nothing when it is up to the person alone, or to guests, who get no notification. */
export function Nudge({ poll }: { poll: Poll }) {
  const { t } = useTranslation();
  const me = useMe();
  const { id, members, canEdit } = usePlan();
  const nudge = useChange(() => api.nudge(id, poll.id), () => toast.success(t("polls.nudged")));
  if (!canEdit || poll.closed || !missing(poll, members).some((p) => p.id !== me.id)) return null;
  const may = canNudge(poll);
  return (
    <Button variant="outline" size="sm" loading={nudge.isPending} disabled={!may} onClick={() => nudge.mutate()}>
      <Bell data-icon="inline-start" aria-hidden />
      {t(may ? "polls.nudge" : "polls.nudged")}
    </Button>
  );
}
