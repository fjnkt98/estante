import { describe, expect, it } from "vitest";
import { normalizeProductDraft, validateProductDraft } from "./productDraft";

describe("validateProductDraft", () => {
  it("accepts a complete draft", () => {
    expect(
      validateProductDraft({
        sku: "sku-1",
        name: "棚",
        priceCents: 100,
        currency: "JPY",
      }),
    ).toEqual([]);
  });

  it("rejects an empty sku", () => {
    const errors = validateProductDraft({
      sku: " ",
      name: "棚",
      priceCents: 100,
      currency: "JPY",
    });
    expect(errors.map((e) => e.field)).toContain("sku");
  });
});

describe("normalizeProductDraft", () => {
  it("trims and uppercases currency", () => {
    expect(
      normalizeProductDraft({
        sku: " sku-1 ",
        name: " 棚 ",
        priceCents: 100,
        currency: "jpy",
      }),
    ).toEqual({
      sku: "sku-1",
      name: "棚",
      priceCents: 100,
      currency: "JPY",
    });
  });
});
