import { Download } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kipit-labs/kipitidy/button";

import { megabytes } from "./album";

/** A video as it was filmed: it starts before all of it came. Never converted, so some browsers can't play it. */
export function Player({ src, poster, name, size }: { src: string; poster: string; name: string; size: number }) {
  const { t } = useTranslation();
  const [cannot, setCannot] = useState(false);
  if (cannot)
    return (
      <div role="alert" className="flex h-full flex-col items-center justify-center gap-3 text-center">
        <p className="text-lg font-medium">{t("photos.cannotPlay")}</p>
        <p className="max-w-sm text-sm text-muted-foreground">{t("photos.cannotPlayHint")}</p>
        <Button asChild>
          <a href={src} download>
            <Download data-icon="inline-start" aria-hidden />
            {t("photos.downloadSize", { n: megabytes(size) })}
          </a>
        </Button>
      </div>
    );
  return (
    <video
      src={src}
      poster={poster}
      aria-label={name}
      controls
      playsInline
      preload="metadata"
      className="absolute inset-0 size-full object-contain"
      onError={() => setCannot(true)}
      // Its sound alone would play.
      onLoadedMetadata={(e) => e.currentTarget.videoWidth === 0 && setCannot(true)}
    />
  );
}
