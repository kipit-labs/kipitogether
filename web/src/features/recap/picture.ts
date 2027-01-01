/** The picture to share: made here, so it says what is written on it and nothing else. What the photo's file knows, such as
 * where it was taken, isn't in it. */
export const SIZE = { width: 1080, height: 1350 };

const load = async (src: string) => {
  const img = new Image();
  img.src = src;
  await img.decode();
  return img;
};

const PAD = 72;

/** text in lines no wider than width. */
function wrap(g: CanvasRenderingContext2D, text: string, width: number): string[] {
  const lines: string[] = [];
  for (const word of text.split(" ")) {
    const longer = lines.length ? `${lines.at(-1)} ${word}` : word;
    if (lines.length && g.measureText(longer).width <= width) lines[lines.length - 1] = longer;
    else lines.push(word);
  }
  return lines;
}

/** Draws the picture and gives its JPEG: photo is where that is, undefined for none. Throws when it can't be read. */
export async function draw(canvas: HTMLCanvasElement, { photo, title, lines }: { photo?: string; title: string; lines: string[] }, signal: AbortSignal): Promise<Blob | undefined> {
  const img = photo ? await load(photo) : undefined;
  const style = getComputedStyle(document.documentElement);
  const color = (name: string) => style.getPropertyValue(name).trim();
  const family = getComputedStyle(document.body).fontFamily;
  await Promise.all([document.fonts.load(`600 88px ${family}`), document.fonts.load(`400 46px ${family}`)]);
  if (signal.aborted) return undefined;
  const { width, height } = SIZE;
  Object.assign(canvas, SIZE);
  const g = canvas.getContext("2d")!;
  g.fillStyle = color("--recap-sky");
  g.fillRect(0, 0, width, height);
  if (img) {
    const scale = Math.max(width / img.naturalWidth, height / img.naturalHeight);
    const [w, h] = [img.naturalWidth * scale, img.naturalHeight * scale];
    g.drawImage(img, (width - w) / 2, (height - h) / 2, w, h);
    const shade = g.createLinearGradient(0, height * 0.4, 0, height);
    shade.addColorStop(0, "transparent");
    shade.addColorStop(1, color("--recap-ink"));
    g.fillStyle = shade;
    g.fillRect(0, 0, width, height);
  }
  g.fillStyle = img ? "white" : color("--recap-ink");
  const rows = [...lines].reverse().map((text) => ({ text, font: `400 46px ${family}`, tall: 62 }));
  const write = [...rows, { text: title, font: `600 88px ${family}`, tall: 98 }];
  let y = height - PAD;
  for (const { text, font, tall } of write) {
    g.font = font;
    for (const line of wrap(g, text, width - 2 * PAD).reverse()) {
      g.fillText(line, PAD, y, width - 2 * PAD);
      y -= tall;
    }
    y -= 8;
  }
  return new Promise((done) => canvas.toBlob((blob) => done(signal.aborted || !blob ? undefined : blob), "image/jpeg", 0.9));
}
