import { useTranslation } from "react-i18next";

import type { Photo } from "@/lib/api";

/** How many of each there are, as people say it: "9 photos, 4 videos". */
export function useCount() {
  const { t } = useTranslation();
  return (photos: Photo[]) => {
    const videos = photos.filter((p) => p.video).length;
    const stills = photos.length - videos;
    return [(stills > 0 || !videos) && t("photos.count", { count: stills }), videos > 0 && t("photos.videos", { count: videos })].filter(Boolean).join(", ");
  };
}
