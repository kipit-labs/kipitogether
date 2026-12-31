import { api } from "@/lib/api";

// This browser's side of Web Push: the service worker shows what the server sends (public/sw.js).

/** Push needs a secure context (HTTPS or localhost) and a browser with the Push API. */
export const pushSupported = () => window.isSecureContext && "serviceWorker" in navigator && "PushManager" in window && "Notification" in window;

/** iPhone and iPad have push only in the app added to the home screen. */
export const pushNeedsInstall = () => /iPad|iPhone|iPod/.test(navigator.userAgent) && !("PushManager" in window);

/** The user blocked notifications for this site: only the browser's settings let them back. */
export const pushBlocked = () => "Notification" in window && Notification.permission === "denied";

/** This browser's push subscription, if it has one. */
export async function currentPushSubscription() {
  if (!pushSupported()) return null;
  const reg = await navigator.serviceWorker.getRegistration("/");
  return (await reg?.pushManager.getSubscription()) ?? null;
}

/** Asks for the permission, subscribes this browser with the server's key and registers it. False when refused. */
export async function enablePush(publicKey: string) {
  if ((await Notification.requestPermission()) !== "granted") return false;
  await navigator.serviceWorker.register("/sw.js");
  const reg = await navigator.serviceWorker.ready;
  const key = fromB64(publicKey);
  let sub = await reg.pushManager.getSubscription();
  const old = sub?.options.applicationServerKey;
  // Made with another key (the server's data was reset): unusable.
  if (sub && (!old || !sameBytes(new Uint8Array(old), key))) {
    await sub.unsubscribe();
    sub = null;
  }
  sub ??= await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: key });
  await api.subscribePush(deviceName(navigator.userAgent), sub.toJSON());
  return true;
}

export async function disablePush() {
  const sub = await currentPushSubscription();
  if (!sub) return;
  await api.unsubscribePush(sub.endpoint);
  await sub.unsubscribe();
}

const fromB64 = (s: string) => Uint8Array.from(atob(s.replace(/-/g, "+").replace(/_/g, "/")), (c) => c.charCodeAt(0));
const sameBytes = (a: Uint8Array, b: Uint8Array) => a.length === b.length && a.every((v, i) => v === b[i]);

/** "Chrome on Android", to tell devices apart. */
export function deviceName(ua: string) {
  const first = (names: [RegExp, string][]) => names.find(([re]) => re.test(ua))?.[1];
  const browser = first([[/Edg\//, "Edge"], [/Firefox\/|FxiOS/, "Firefox"], [/Chrome\/|CriOS/, "Chrome"], [/Safari\//, "Safari"]]) ?? "Browser";
  const os = first([[/iPhone|iPad|iPod/, "iOS"], [/Android/, "Android"], [/Mac OS X/, "macOS"], [/Windows/, "Windows"], [/Linux|CrOS/, "Linux"]]);
  return os ? `${browser} on ${os}` : browser;
}
