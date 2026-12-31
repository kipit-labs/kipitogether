import type { ReactNode } from "react";
import { useNavigate } from "react-router";
import { SocialProvider as Provider } from "@kipit-labs/social";

import { fetcher } from "@/lib/api";
import { useMe } from "@/lib/auth";

import { friendPath } from "./link";

/** The shared friends UI on kipitogether's routes and session. */
export function SocialProvider({ children }: { children: ReactNode }) {
  const navigate = useNavigate();
  return (
    <Provider
      apiBase="/api/social"
      appName="kipitogether"
      href={(person) => friendPath(person.id)}
      viewerId={useMe().id}
      navigate={(href) => void navigate(href)}
      fetcher={fetcher}
    >
      {children}
    </Provider>
  );
}
