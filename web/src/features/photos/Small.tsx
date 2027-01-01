import { useState } from "react";

import { usePlan } from "@/features/trips/useTrip";
import { api, type Photo } from "@/lib/api";

/** A photo or a video, small: nothing of a video whose sender's browser couldn't draw it. */
export function Small({ photo, className, loading }: { photo: Photo; className: string; loading?: "lazy" }) {
  const { id } = usePlan();
  const [none, setNone] = useState(false);
  return none ? null : <img src={api.photoURL(id, photo.id, "thumb")} alt="" loading={loading} className={className} onError={() => setNone(!!photo.video)} />;
}
