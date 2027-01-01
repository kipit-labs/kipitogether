import "maplibre-gl/dist/maplibre-gl.css";

import * as maplibre from "maplibre-gl";
import workerUrl from "maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url";
import { useTheme } from "next-themes";
import { useEffect, useRef, useState } from "react";
import { cn } from "cn";

maplibre.setWorkerUrl(workerUrl);

// kipitrek's maps, and the only thing the app's pages ask of another site (csp in internal/delivery/http/headers.go).
const style = (dark: boolean) => `https://basemaps.cartocdn.com/gl/${dark ? "dark-matter" : "positron"}-gl-style/style.json`;

/** Places along the route to pick from: at is [lon, lat]; a video is marked by a triangle. */
export type Pins = { pins?: { id: string; at: [number, number]; label: string; video?: boolean }[]; picked?: string; onPick?: (id: string) => void };

/** The route on a map, over its outline until the map is there: without signal it never is. Loaded on its own, being big. */
export default function RouteMap({ track, still, pins, picked, onPick }: { track: number[][][]; still?: boolean } & Pins) {
  const box = useRef<HTMLDivElement>(null);
  const [map, setMap] = useState<maplibre.Map>(); // once it is drawn
  const dark = useTheme().resolvedTheme === "dark";
  useEffect(() => {
    const el = box.current!;
    const color = getComputedStyle(el).getPropertyValue("--hike").trim();
    const points = track.flat() as [number, number][];
    const bounds = points.reduce((b, [lon, lat]) => b.extend([lon, lat]), new maplibre.LngLatBounds());
    let map: maplibre.Map;
    try {
      map = new maplibre.Map({ container: el, style: style(dark), bounds, fitBoundsOptions: { padding: 32, maxZoom: 15 }, interactive: !still, attributionControl: { compact: false } });
    } catch {
      return; // no WebGL here: the outline stays
    }
    map.on("load", () => {
      map.addSource("route", { type: "geojson", data: { type: "Feature", properties: {}, geometry: { type: "MultiLineString", coordinates: track } } });
      map.addLayer({ id: "route", type: "line", source: "route", layout: { "line-cap": "round", "line-join": "round" }, paint: { "line-color": color, "line-width": 4 } });
      const ends = [points[0], points[points.length - 1]].map((p) => ({ type: "Feature" as const, properties: {}, geometry: { type: "Point" as const, coordinates: p.slice(0, 2) } }));
      map.addSource("ends", { type: "geojson", data: { type: "FeatureCollection", features: ends } });
      map.addLayer({ id: "ends", type: "circle", source: "ends", paint: { "circle-radius": 5, "circle-color": "#ffffff", "circle-stroke-color": color, "circle-stroke-width": 3 } });
      setMap(map);
    });
    map.on("error", () => {}); // a tile missing, or no signal: what there is stays
    return () => {
      setMap(undefined);
      map.remove();
    };
  }, [track, dark, still]);
  const pick = useRef(onPick);
  useEffect(() => {
    pick.current = onPick;
  });
  const marks = JSON.stringify(pins ?? []); // what they say: each render makes them anew
  useEffect(() => {
    if (!map) return;
    const all = (JSON.parse(marks) as NonNullable<Pins["pins"]>).map(({ id, at, label, video }) => {
      const button = document.createElement("button");
      button.type = "button";
      button.ariaLabel = label;
      const on = id === picked;
      button.ariaPressed = String(on);
      if (video) {
        const play = button.appendChild(document.createElement("span"));
        play.className = cn("block size-2.5 translate-x-px [clip-path:polygon(10%_0,100%_50%,10%_100%)]", on ? "bg-background" : "bg-hike");
      }
      button.className = cn("flex items-center justify-center rounded-full border-3 border-hike shadow-sm outline-none focus-visible:ring-3 focus-visible:ring-ring/50", on ? "z-10 size-6 bg-hike ring-2 ring-background" : cn("bg-background", video ? "size-6" : "size-4.5"));
      button.onclick = () => pick.current?.(id);
      return new maplibre.Marker({ element: button }).setLngLat(at).addTo(map);
    });
    return () => {
      for (const m of all) m.remove();
    };
  }, [map, marks, picked]);
  return <div ref={box} className={cn("!absolute inset-0 transition-opacity [&_.maplibregl-ctrl-attrib]:text-[10px]", !map && "opacity-0")} />;
}
