import { useQuery } from "@tanstack/react-query";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import { Navigate, useLocation, useNavigate } from "react-router";
import {
  AcceptInvite,
  AccountsProvider,
  ConfirmEmail,
  ForgotPassword,
  LinkAccount,
  NewRecoveryCodes,
  Register,
  ResetPassword,
  SecondStep,
  Setup,
  SignIn,
  VerifyEmail,
} from "@kipit-labs/accounts";
import { Button } from "@kipit-labs/kipitidy/button";
import { Loading } from "@kipit-labs/kipitidy/loading";

import { DemoBanner } from "@/demo/DemoBanner";
import { isLanguage, setLanguage } from "@/i18n";
import { fetcher, pictureOf } from "@/lib/api";
import { authQuery, signedOutPaths } from "@/lib/auth";
import { forget, useKeptSince } from "@/lib/kept";
import { useOnline } from "@/lib/online";
import { currentPushSubscription } from "@/lib/push";

import { GuestPage } from "./features/guests/GuestPage";
import { Layout } from "./features/layout/Layout";
import { AccountsLayout } from "./features/layout/TopBar";

const onLanguage = (lng: string) => isLanguage(lng) && setLanguage(lng);

const paths = { audit: (email?: string) => `/admin/audit?${new URLSearchParams(email ? { email } : {})}` };

/** The accounts package's pages on kipitogether's router and requests; with a provider, it is the home one. */
export function App() {
  const navigate = useNavigate();
  const auth = useQuery(authQuery).data;
  const home = auth?.oidc
    ? { name: new URL(auth.oidc).host, start: "/api/auth/oidc/start", account: auth.account }
    : undefined;
  return (
    <AccountsProvider
      appName="kipitogether"
      logo={
        <span className="flex items-center justify-center gap-2 font-heading text-lg font-semibold">
          <img src="/icon.svg" alt="" className="size-7" />
          kipitogether
        </span>
      }
      navigate={(href, options) => void navigate(href, options)}
      fetcher={fetcher}
      home={home}
      paths={paths}
      providers={false}
      usernames={false}
      onLanguage={onLanguage}
      page={AccountsLayout}
      picture={pictureOf}
    >
      <Screen />
      <NewRecoveryCodes />
    </AccountsProvider>
  );
}

/** Shows the sign-in screen the auth state calls for, else the app. */
function Screen() {
  const auth = useQuery(authQuery);
  const { pathname } = useLocation();
  const online = useOnline();
  const language = auth.data?.user?.language;
  // The account's language follows the user across devices.
  useEffect(() => {
    if (isLanguage(language)) setLanguage(language);
  }, [language]);
  // Opened offline (the shell kept by sw.js) with a trip kept or not, the account is asked for once the connection is back.
  const { isError, refetch } = auth;
  const since = useKeptSince();
  const stale = isError || !!since;
  useEffect(() => {
    if (online && stale) void refetch();
    // Not on `stale` itself: with a connection but no server, that would ask again and again.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [online, refetch]);
  // Signed out, this device keeps nothing of the trips, and no longer rings for them.
  const signedOut = !!auth.data && !auth.data.user;
  useEffect(() => {
    if (!signedOut) return;
    forget();
    void currentPushSubscription().then((sub) => sub?.unsubscribe());
  }, [signedOut]);

  const offline = !online && !auth.data;
  if (auth.isPending && !offline) return <Loading className="min-h-svh items-center" />;
  if (auth.isError || !auth.data) return <Failed offline={offline} retry={() => auth.refetch()} />;
  const { setupRequired, registrationOpen, mfa, user } = auth.data;
  // An emailed link works signed in too: it may be another account's, or the person's on a shared device.
  if (pathname === "/reset-password") return <ResetPassword />;
  if (pathname === "/verify-email") return <VerifyEmail />;
  if (pathname === "/confirm-email" && !setupRequired) return <ConfirmEmail />;
  if (pathname === "/invite") return <AcceptInvite />;
  if (pathname === "/g") return <GuestPage />;
  if (!user) {
    if (setupRequired) return <Setup />;
    if (mfa?.length) return <SecondStep methods={mfa} />;
    if (pathname === "/link-account") return <LinkAccount />;
    if (pathname === "/forgot-password") return <ForgotPassword />;
    if (pathname === "/register" && registrationOpen) return <Register />;
    return (
      <>
        {import.meta.env.MODE === "demo" && <DemoBanner />}
        <SignIn />
      </>
    );
  }
  if (signedOutPaths.includes(pathname)) return <Navigate to="/" replace />;
  return <Layout />;
}

/** The app couldn't start: offline, or the server didn't answer. */
function Failed({ offline, retry }: { offline: boolean; retry: () => void }) {
  const { t } = useTranslation();
  return (
    <div className="flex min-h-svh flex-col items-center justify-center gap-4 p-4 text-center">
      <p role={offline ? "status" : undefined}>{t(offline ? "errors.offline" : "errors.network")}</p>
      <Button variant="outline" onClick={retry}>
        {t("common.retry")}
      </Button>
    </div>
  );
}
