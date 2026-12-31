// An amount is an integer of minor units (cents) of an ISO 4217 currency, as kipitspend sends and takes it: never a
// fraction of a unit in a float.

/** The most kipitspend takes. */
const MAX_AMOUNT = 9_999_999_999_999n;

const digits = (currency: string) => new Intl.NumberFormat("en", { style: "currency", currency }).resolvedOptions().maximumFractionDigits ?? 2;

/** Reads "12.30", "12,3" or "12"; undefined when it isn't an amount above zero the currency can hold. */
export function parseAmount(text: string, currency: string): number | undefined {
  const m = /^(\d+)(?:[.,](\d+))?$/.exec(text.trim());
  const frac = m?.[2] ?? "";
  if (!m || frac.length > digits(currency)) return undefined;
  const n = BigInt(m[1] + frac.padEnd(digits(currency), "0"));
  return n > 0n && n <= MAX_AMOUNT ? Number(n) : undefined;
}

/** "12.30", as parseAmount reads it. */
export function plainAmount(amount: number, currency: string): string {
  const places = digits(currency);
  const s = String(amount).padStart(places + 1, "0");
  return places ? `${s.slice(0, -places)}.${s.slice(-places)}` : s;
}

/** "€12.30" in the language, without the cents of a round amount: "€12". */
export function formatAmount(amount: number, currency: string, language: string): string {
  // Intl formats a decimal string exactly (ES2023); typed as a number by the ES2022 lib.
  return new Intl.NumberFormat(language, { style: "currency", currency, trailingZeroDisplay: "stripIfInteger" } as Intl.NumberFormatOptions).format(plainAmount(amount, currency) as unknown as number);
}
