import { useTranslation } from "react-i18next";
import { cn } from "cn";

import type { Hike } from "@/lib/api";

/** A hike's heights along the way; nothing when they aren't known. */
export function Profile({ hike, className }: { hike: Hike; className?: string }) {
  const { t } = useTranslation();
  const points = hike.profile ?? [];
  if (points.length < 2) return null;
  const heights = points.map(([, y]) => y);
  const low = Math.min(...heights);
  const tall = Math.max(Math.max(...heights) - low, 100); // flat ground stays flat
  const far = points[points.length - 1][0] || 1;
  const line = points.map(([x, y]) => `${((x / far) * 400).toFixed(1)} ${(94 - ((y - low) / tall) * 88).toFixed(1)}`).join("L");
  return (
    <svg viewBox="0 0 400 96" preserveAspectRatio="none" role="img" aria-label={t("hikes.profile", { name: hike.name })} className={cn("block w-full text-hike", className)}>
      <path d={`M${line}V96H0Z`} className="fill-current opacity-20" />
      <path d={`M${line}`} fill="none" stroke="currentColor" strokeWidth="2" vectorEffect="non-scaling-stroke" />
    </svg>
  );
}

/** A route's shape, north up: what shows without a map. */
export function Outline({ track }: { track: number[][][] }) {
  const points = track.flat();
  const lats = points.map((p) => p[1]);
  const squeeze = Math.cos((((Math.min(...lats) + Math.max(...lats)) / 2) * Math.PI) / 180);
  const at = ([lon, lat]: number[]) => [lon * squeeze, -lat];
  const all = points.map(at);
  const [x, y] = [Math.min(...all.map((p) => p[0])), Math.min(...all.map((p) => p[1]))];
  const size = Math.max(Math.max(...all.map((p) => p[0])) - x, Math.max(...all.map((p) => p[1])) - y) || 1;
  const d = track.map((seg) => `M${seg.map((p) => at(p).map((v, i) => (((v - (i ? y : x)) / size) * 100).toFixed(2)).join(" ")).join("L")}`).join("");
  const [w, h] = [(Math.max(...all.map((p) => p[0])) - x) / size, (Math.max(...all.map((p) => p[1])) - y) / size].map((v) => v * 100);
  return (
    <svg viewBox={`-8 -8 ${w + 16} ${h + 16}`} aria-hidden className="absolute inset-0 size-full p-2 text-hike">
      <path d={d} fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" vectorEffect="non-scaling-stroke" />
    </svg>
  );
}
