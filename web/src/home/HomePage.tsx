import type { ReactNode } from "react";

import type { Language } from "@/i18n";
import { languageOptions } from "@/i18n/languages";

import en from "./en.json";
import fr from "./fr.json";
import { DatePoll, Mine, OnTheDay, ToADay } from "./visuals";

export type Texts = typeof en;
// Its own texts, not the app's catalogs: the app doesn't carry them. The type refuses a key one language misses.
const texts: Record<Language, Texts> = { en, fr };

const base = "/kipitogether/";
const site = `https://kipit-labs.github.io${base}`;
const repo = "https://github.com/kipit-labs/kipitogether";
const pathOf = (lang: Language) => (lang === "en" ? "" : `${lang}/`);
const demo = (lang: Language) => `${base}demo/?lang=${lang}`;

/** The website's page in a language, a whole document; css is its stylesheet's file. */
export function HomePage({ lang, css }: { lang: Language; css: string }) {
  const t = texts[lang];
  return (
    <html lang={lang}>
      <head>
        <meta charSet="UTF-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1.0, viewport-fit=cover" />
        <title>{t.title}</title>
        <meta name="description" content={t.description} />
        <link rel="canonical" href={site + pathOf(lang)} />
        {languageOptions.map(({ value }) => (
          <link key={value} rel="alternate" hrefLang={value} href={site + pathOf(value)} />
        ))}
        <link rel="icon" href={`${base}icon.svg`} type="image/svg+xml" />
        <link rel="apple-touch-icon" href={`${base}apple-touch-icon.png`} />
        <meta name="theme-color" content="#e5e5ea" media="(prefers-color-scheme: light)" />
        <meta name="theme-color" content="#26262b" media="(prefers-color-scheme: dark)" />
        <meta property="og:type" content="website" />
        <meta property="og:site_name" content="kipitogether" />
        <meta property="og:title" content={t.title} />
        <meta property="og:description" content={t.description} />
        <meta property="og:url" content={site + pathOf(lang)} />
        <meta property="og:image" content={`${site}og.png`} />
        <meta property="og:image:width" content="1200" />
        <meta property="og:image:height" content="630" />
        <meta name="twitter:card" content="summary_large_image" />
        <link rel="stylesheet" href={base + css} />
      </head>
      <body className="bg-page font-sans text-ink antialiased">
        <Header t={t} lang={lang} />
        <main>
          <Hero t={t} lang={lang} />
          <div className="pt-6 md:pt-10">
            <Section title={t.day.title} aside={<OnTheDay t={t.day} />}>
              <p>{t.day.text}</p>
              <p>{t.day.offline}</p>
            </Section>
            <Section title={t.ideas.title} aside={<ToADay t={t.ideas} />} flip>
              <p>{t.ideas.text}</p>
              <p>{t.ideas.move}</p>
            </Section>
            <Section title={t.todos.title} aside={<Mine t={t.todos} />}>
              <p>{t.todos.text}</p>
              <p>{t.todos.tell}</p>
            </Section>
          </div>
          <Details t={t.details} />
          <Closing t={t} lang={lang} />
        </main>
        <footer className={`${container} flex flex-wrap items-center justify-between gap-4 py-8 text-sm text-soft`}>
          <span className="flex items-center gap-2">
            <Logo size={20} />
            kipitogether
          </span>
          <a href={repo} className="rounded py-1 underline underline-offset-4 hover:text-ink">
            {t.github}
          </a>
        </footer>
      </body>
    </html>
  );
}

const headline = "font-display font-bold tracking-[-0.035em] text-balance";
const container = "mx-auto max-w-7xl px-4 sm:px-8";
/** On the field, focus rings take its ink. */
const onField = "bg-field text-on-field [&_:focus-visible]:outline-on-field";

const Logo = ({ size }: { size: number }) => (
  <img src={`${base}icon.svg`} alt="" width={size} height={size} className="rounded-md dark:ring-1 dark:ring-white/20" />
);

function Header({ t, lang }: { t: Texts; lang: Language }) {
  return (
    <header className={onField}>
      <div className={`${container} flex items-center justify-between gap-3 py-4`}>
        <a href={base + pathOf(lang)} className="flex items-center gap-2 rounded-md font-display text-lg font-bold tracking-tight">
          <Logo size={28} />
          <span className="max-[23rem]:sr-only">kipitogether</span>
        </a>
        <nav aria-label={t.nav} className="flex items-center gap-1 text-sm font-medium">
          {languageOptions.map(({ value, label, flag: Flag }) => (
            <a
              key={value}
              href={base + pathOf(value)}
              hrefLang={value}
              lang={value}
              aria-label={label}
              title={label}
              aria-current={lang === value ? "true" : undefined}
              className="grid h-10 w-10 place-items-center rounded-full hover:bg-on-field/10 aria-[current]:bg-on-field/20"
            >
              <Flag className="h-3 w-4.5 rounded-[2px] shadow-[0_0_0_0.5px_rgb(0_0_0/0.3)]" />
            </a>
          ))}
          <a href={`${repo}#quick-start`} className="rounded-full px-3 py-2.5 whitespace-nowrap hover:bg-on-field/10">
            {t.install}
          </a>
          {/* On phones the hero's button, just below, is enough. */}
          <a href={demo(lang)} className="rounded-full bg-action px-4 py-2.5 whitespace-nowrap text-on-action hover:opacity-90 max-sm:hidden">
            {t.demo}
          </a>
        </nav>
      </div>
    </header>
  );
}

/** The demo (src/demo) first: it needs no server. */
function Actions({ t, lang }: { t: Texts; lang: Language }) {
  return (
    <div className="mt-8 flex flex-wrap items-center gap-2">
      <a href={demo(lang)} className="rounded-full bg-action px-6 py-3.5 font-semibold text-on-action hover:opacity-90">
        {t.demo}
      </a>
      <a href={`${repo}#quick-start`} className="rounded-full px-5 py-3.5 font-semibold hover:bg-on-field/10">
        {t.install}
      </a>
    </div>
  );
}

/** The headline on the grey field, and a date poll hanging over its edge. */
function Hero({ t, lang }: { t: Texts; lang: Language }) {
  return (
    <section className="relative">
      <div aria-hidden className="absolute inset-x-0 top-0 bottom-32 bg-field lg:bottom-16" />
      <div className={`${container} relative grid gap-12 pt-10 text-on-field sm:pt-14 lg:grid-cols-12 lg:gap-8 lg:pt-12 [&_:focus-visible]:outline-on-field`}>
        <div className="lg:col-span-7">
          <h1 className={`${headline} max-w-[10ch] text-[clamp(2.75rem,6.6vw,6rem)] leading-[0.94]`}>{t.hero.title}</h1>
          <p className="mt-6 max-w-[33rem] text-lg leading-relaxed text-pretty text-on-field-soft sm:text-xl">{t.hero.text}</p>
          <Actions t={t} lang={lang} />
        </div>
        <div className="lg:col-span-5 lg:pt-6">
          <DatePoll t={t.poll} />
        </div>
      </div>
    </section>
  );
}

function Section({ title, aside, flip, children }: { title: string; aside: ReactNode; flip?: boolean; children: ReactNode }) {
  return (
    <section className={`${container} grid items-center gap-10 py-14 md:py-20 lg:grid-cols-12`}>
      <div className={flip ? "lg:order-2 lg:col-span-5 lg:col-start-8" : "lg:col-span-5"}>
        <h2 className={`${headline} text-[clamp(2rem,3.8vw,3.25rem)] leading-none`}>{title}</h2>
        <div className="mt-5 max-w-[36rem] space-y-4 text-lg leading-relaxed text-pretty text-soft">{children}</div>
      </div>
      <div className={flip ? "min-w-0 lg:order-1 lg:col-span-6" : "min-w-0 lg:col-span-6 lg:col-start-7"}>{aside}</div>
    </section>
  );
}

function Details({ t }: { t: Texts["details"] }) {
  return (
    <section className={`${container} py-14 md:py-20`}>
      <h2 className={`${headline} text-[clamp(2rem,3.8vw,3.25rem)] leading-none`}>{t.title}</h2>
      <dl className="mt-10 grid gap-x-12 sm:grid-cols-2 lg:grid-cols-3">
        {t.list.map((d) => (
          <div key={d.term} className="border-t border-line py-6">
            <dt className="font-display text-xl font-semibold tracking-tight">{d.term}</dt>
            <dd className="mt-2 leading-relaxed text-pretty text-soft">{d.text}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}

/** The field again, with the icon's calendar. */
function Closing({ t, lang }: { t: Texts; lang: Language }) {
  return (
    <section className={`${onField} relative mt-10 overflow-hidden`}>
      <svg
        viewBox="4 8 13 14"
        aria-hidden
        className="absolute right-24 -bottom-16 h-full opacity-40 max-lg:hidden"
        fill="none"
        stroke="currentColor"
        strokeWidth={1.1}
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        <rect x="5.5" y="10.5" width="10" height="10" rx="1.6" />
        <path d="M8.3 9v3M12.7 9v3" />
        <circle cx="12.4" cy="17.2" r="1.4" fill="currentColor" stroke="none" />
      </svg>
      <div className={`${container} relative py-20 md:py-28`}>
        <h2 className={`${headline} max-w-[13ch] text-[clamp(2.5rem,5.6vw,5rem)] leading-[0.95]`}>{t.closing.title}</h2>
        <p className="mt-5 max-w-[30rem] text-lg leading-relaxed text-on-field-soft">{t.closing.text}</p>
        <Actions t={t} lang={lang} />
      </div>
    </section>
  );
}
