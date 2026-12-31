// Writes the website, web/pages/, published at https://kipit-labs.github.io/kipitogether/ (.github/workflows/pages.yml):
// English at its root, French in fr/. Run by pnpm pages, after its two Vite builds and before the demo's, which goes in demo/ (src/demo, vite.demo.config.ts).
import { copyFile, mkdir, readdir, rm, writeFile } from "node:fs/promises";

const at = (path) => new URL(`../${path}`, import.meta.url);
const { render } = await import(at("pages-ssr/entry-server.js"));

const css = (await readdir(at("pages/assets"))).filter((f) => f.endsWith(".css"));
if (css.length !== 1) throw new Error(`expected one stylesheet in pages/assets, found: ${css}`);
await mkdir(at("pages/fr"));
await writeFile(at("pages/index.html"), render("en", `assets/${css[0]}`));
await writeFile(at("pages/fr/index.html"), render("fr", `assets/${css[0]}`));
for (const f of ["public/icon.svg", "public/apple-touch-icon.png", "src/home/og.png"]) await copyFile(at(f), at(`pages/${f.split("/").at(-1)}`));
await rm(at("pages-ssr"), { recursive: true });
