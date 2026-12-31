import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useId } from "react";
import { useTranslation } from "react-i18next";
import { Switch } from "@kipit-labs/kipitidy/switch";

import { api } from "@/lib/api";
import { currentPushSubscription, disablePush, enablePush, pushBlocked, pushNeedsInstall, pushSupported } from "@/lib/push";

/** Notifications on this device, on or off. */
export function Notifications() {
  const { t } = useTranslation();
  const id = useId();
  const client = useQueryClient();
  const supported = pushSupported() && import.meta.env.MODE !== "demo";
  const server = useQuery({ queryKey: ["push"], queryFn: api.push, enabled: supported });
  const mine = useQuery({ queryKey: ["push", "this"], queryFn: currentPushSubscription, enabled: supported });
  const on = !!mine.data && !!server.data?.devices.some((d) => d.endpoint === mine.data?.endpoint);
  const toggle = useMutation({
    meta: { error: t("push.failed") },
    mutationFn: async (want: boolean) => (want ? enablePush(server.data!.publicKey) : disablePush().then(() => true)),
    onSettled: () => client.invalidateQueries({ queryKey: ["push"] }),
  });
  if (!supported) return <p className="text-sm text-muted-foreground">{t(pushNeedsInstall() ? "push.needsInstall" : "push.unsupported")}</p>;
  if (pushBlocked() || toggle.data === false) return <p className="text-sm text-muted-foreground">{t("push.blocked")}</p>;
  return (
    <div className="flex items-center justify-between gap-4">
      <label htmlFor={id} className="text-sm font-medium">
        {t("push.thisDevice")}
      </label>
      <Switch id={id} checked={on} disabled={!server.data || mine.isPending || toggle.isPending} onCheckedChange={(v) => toggle.mutate(v)} />
    </div>
  );
}
