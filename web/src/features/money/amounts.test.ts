import { expect, test } from "vitest";

import { formatAmount, parseAmount } from "./amounts";

test("reads an amount as typed", () => {
  for (const [text, currency, want] of [
    ["12.30", "EUR", 1230],
    [" 12,3 ", "EUR", 1230],
    ["12", "EUR", 1200],
    ["0.07", "EUR", 7],
    ["1200", "JPY", 1200],
    ["1.234", "KWD", 1234],
    ["99999999999.99", "EUR", 9_999_999_999_999],
  ] as const)
    expect(parseAmount(text, currency), text).toBe(want);
  for (const [text, currency] of [["", "EUR"], ["0", "EUR"], ["-3", "EUR"], ["12.345", "EUR"], ["12.5", "JPY"], ["1e3", "EUR"], ["1,200.50", "EUR"], ["100000000000", "EUR"]] as const)
    expect(parseAmount(text, currency), text).toBeUndefined();
});

test("shows an amount, without the cents of a round one", () => {
  expect(formatAmount(1230, "EUR", "en")).toBe("€12.30");
  expect(formatAmount(80000, "EUR", "en")).toBe("€800");
  expect(formatAmount(7, "EUR", "en")).toBe("€0.07");
  expect(formatAmount(1200, "JPY", "en")).toBe("¥1,200");
  expect(formatAmount(1230, "EUR", "fr").replace(/\s/g, " ")).toBe("12,30 €");
});
