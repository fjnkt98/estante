import { describe, expect, it } from "vitest";
import { validateProjectDraft, validateTenantDraft } from "./onboarding";

describe("validateTenantDraft", () => {
  it("rejects an empty name", () => {
    expect(validateTenantDraft({ name: "  " })).toEqual([{ field: "name", message: "表示名を入力してください" }]);
  });

  it("accepts a trimmed name", () => {
    expect(validateTenantDraft({ name: "棚" })).toEqual([]);
  });
});

describe("validateProjectDraft", () => {
  it("accepts ja and JPY", () => {
    expect(validateProjectDraft({ language: "ja", currency: "JPY" })).toEqual([]);
  });

  it("rejects an unknown currency", () => {
    expect(validateProjectDraft({ language: "en", currency: "EUR" })).toEqual([
      { field: "currency", message: "通貨は JPY か USD です" },
    ]);
  });
});
