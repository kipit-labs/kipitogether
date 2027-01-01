/** How long a browser may take to show a video's picture: on a phone, one that can't play it may never say so. */
const WAIT_MS = 15_000;
const SIDE = 960;

/** What a video looks like half a second in, drawn here as kipitdocs plays none; null for one this browser can't play. */
export async function pictureOf(file: File): Promise<Blob | null> {
  const video = document.createElement("video");
  const url = URL.createObjectURL(file);
  const end = AbortSignal.timeout(WAIT_MS);
  const once = (event: string) =>
    new Promise<void>((resolve, reject) => {
      video.addEventListener(event, () => resolve(), { once: true });
      video.addEventListener("error", reject, { once: true });
      end.addEventListener("abort", reject, { once: true });
    });
  try {
    video.muted = true; // and inline: else an iPhone opens it over the page
    video.playsInline = true;
    video.preload = "auto";
    const ready = once("loadeddata");
    video.src = url;
    await ready;
    const there = once("seeked");
    video.currentTime = Math.min(0.5, video.duration / 2 || 0);
    await there;
    const shrink = Math.max(1, Math.max(video.videoWidth, video.videoHeight) / SIDE);
    const canvas = document.createElement("canvas");
    canvas.width = Math.round(video.videoWidth / shrink);
    canvas.height = Math.round(video.videoHeight / shrink);
    if (!canvas.width) return null; // its sound alone plays
    canvas.getContext("2d")!.drawImage(video, 0, 0, canvas.width, canvas.height);
    return await new Promise((resolve) => canvas.toBlob(resolve, "image/jpeg", 0.85));
  } catch {
    return null;
  } finally {
    video.removeAttribute("src");
    video.load(); // lets the file go
    URL.revokeObjectURL(url);
  }
}
