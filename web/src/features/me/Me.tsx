import { AccountPage, Setting } from "@kipit-labs/accounts";
import { useTranslation } from "react-i18next";
import { SettingsGroup } from "@kipit-labs/kipitidy/settings-group";
import { ThemeSelect } from "@kipit-labs/kipitidy/theme-select";

import { CalendarLink } from "./Calendar";
import { Notifications } from "./Notifications";

/** Settings: the account (profile, language, password, passkeys, second factors, sessions, deletion), with the theme in
 * its profile, then the notifications and the calendar link. */
export function Me() {
  const { t } = useTranslation();
  return (
    <AccountPage
      profile={
        <Setting label={t("settings.theme")}>
          <ThemeSelect size="sm" />
        </Setting>
      }
    >
      <SettingsGroup title={t("push.title")} description={t("push.description")}>
        <Notifications />
      </SettingsGroup>
      <SettingsGroup title={t("calendar.title")} description={t("calendar.hint")}>
        <CalendarLink />
      </SettingsGroup>
      <p className="text-sm text-muted-foreground">{t("settings.private")}</p>
    </AccountPage>
  );
}
