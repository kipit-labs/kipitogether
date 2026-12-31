import { renderToStaticMarkup } from "react-dom/server";

import type { Language } from "@/i18n";

import { HomePage } from "./HomePage";

export const render = (lang: Language, css: string) => `<!doctype html>${renderToStaticMarkup(<HomePage lang={lang} css={css} />)}`;
