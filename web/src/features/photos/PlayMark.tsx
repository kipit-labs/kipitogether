import { Play } from "lucide-react";

/** Says that what it is over is a video. */
export const PlayMark = () => (
  <span aria-hidden className="pointer-events-none absolute inset-0 m-auto flex size-10 items-center justify-center rounded-full bg-background/85 text-foreground">
    <Play className="size-4 fill-current" />
  </span>
);
