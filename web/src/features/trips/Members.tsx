import { Ellipsis } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Link, useNavigate } from "react-router";
import { Button } from "@kipit-labs/kipitidy/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@kipit-labs/kipitidy/dropdown-menu";
import { PersonRow } from "@kipit-labs/kipitidy/person-row";
import { Section } from "@kipit-labs/kipitidy/section";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@kipit-labs/kipitidy/select";
import { SettingsGroup } from "@kipit-labs/kipitidy/settings-group";
import { PageBody } from "@kipit-labs/kipitidy/top-bar";
import { useConnections } from "@kipit-labs/social";

import { Guests } from "@/features/guests/Guests";
import { TopBar } from "@/features/layout/TopBar";
import { api, pictureOf, type Role } from "@/lib/api";
import { useFriendsOn, useMe } from "@/lib/auth";

import { useChange, usePlan } from "./useTrip";

const roles = ["owner", "editor", "viewer"] as const;

/** Who is on the trip and what each may do, which its owners change; adding friends comes first. */
export function Members() {
  const { t } = useTranslation();
  const me = useMe();
  const friendsOn = useFriendsOn();
  const { id, base, name, members, owns } = usePlan();
  const put = useChange(({ person, role }: { person: string; role: Role }) => api.putMember(id, person, role));
  const remove = useChange((person: string) => api.removeMember(id, person));
  const busy = put.isPending || remove.isPending;
  return (
    <>
      <TopBar crumbs={[{ label: name, link: <Link to={base} /> }, { label: t("nav.members") }]} />
      <PageBody className="max-w-3xl">
        {owns && (friendsOn ? <AddFriends busy={busy} onAdd={(person) => put.mutate({ person, role: "editor" })} /> : <p className="text-sm text-muted-foreground">{t("members.needKipitid")}</p>)}
        <SettingsGroup title={t("nav.members")} description={t("members.hint")}>
          <ul aria-label={t("nav.members")} className="divide-y">
            {members.map(({ person, role }) => (
              <li key={person.id} className="py-2.5 first:pt-0 last:pb-0">
                <PersonRow
                  person={person.id === me.id ? { ...person, name: t("members.you", { name: person.name }) } : person}
                  src={pictureOf(person)}
                  action={
                    owns ? (
                      <span className="flex items-center gap-1">
                        <Select value={role} onValueChange={(v) => put.mutate({ person: person.id, role: v as Role })} disabled={busy}>
                          <SelectTrigger size="sm" aria-label={t("members.roleOf", { name: person.name })}>
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            {roles.map((r) => (
                              <SelectItem key={r} value={r}>
                                {t(`members.${r}`)}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                        <DropdownMenu>
                          <DropdownMenuTrigger asChild>
                            <Button
                              variant="ghost"
                              size="icon-sm"
                              className={person.id === me.id ? "invisible" : undefined} // one leaves from the settings
                              aria-label={t("members.actions", { name: person.name })}
                              disabled={busy}
                            >
                              <Ellipsis />
                            </Button>
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
                            <DropdownMenuItem variant="destructive" onSelect={() => remove.mutate(person.id)}>
                              {t("members.remove")}
                            </DropdownMenuItem>
                          </DropdownMenuContent>
                        </DropdownMenu>
                      </span>
                    ) : (
                      <span className="text-muted-foreground">{t(`members.${role}`)}</span>
                    )
                  }
                />
              </li>
            ))}
          </ul>
        </SettingsGroup>
        <Guests />
      </PageBody>
    </>
  );
}

/** One's friends not on the trip yet, to add with a tap. */
function AddFriends({ busy, onAdd }: { busy: boolean; onAdd: (person: string) => void }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { members } = usePlan();
  const friends = useConnections().data?.friends;
  if (!friends) return null;
  const left = friends.filter((f) => !members.some((m) => m.person.id === f.id));
  return (
    <Section
      title={t("members.add")}
      description={t(friends.length === 0 ? "members.noFriends" : left.length === 0 ? "members.allIn" : "members.addHint")}
      actions={
        <Button variant="outline" size="sm" onClick={() => navigate("/friends")}>
          {t("members.makeFriends")}
        </Button>
      }
    >
      {left.length > 0 && (
        <ul aria-label={t("members.add")} className="divide-y">
          {left.map((f) => (
            <li key={f.id} className="py-2 first:pt-0 last:pb-0">
              <PersonRow
                person={f}
                src={pictureOf(f)}
                action={
                  <Button size="sm" disabled={busy} aria-label={t("members.addOne", { name: f.name })} onClick={() => onAdd(f.id)}>
                    {t("common.add")}
                  </Button>
                }
              />
            </li>
          ))}
        </ul>
      )}
    </Section>
  );
}
