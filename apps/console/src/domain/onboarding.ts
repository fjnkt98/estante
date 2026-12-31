export type TenantDraft = {
  name: string;
};

export type ProjectDraft = {
  language: string;
  currency: string;
};

export type DraftError = {
  field: string;
  message: string;
};

export function validateTenantDraft(draft: TenantDraft): DraftError[] {
  const name = draft.name.trim();
  if (name === "") {
    return [{ field: "name", message: "表示名を入力してください" }];
  }
  if ([...name].length > 80) {
    return [{ field: "name", message: "表示名は 80 文字までです" }];
  }
  return [];
}

export function normalizeTenantDraft(draft: TenantDraft): TenantDraft {
  return { name: draft.name.trim() };
}

export function validateProjectDraft(draft: ProjectDraft): DraftError[] {
  const errors: DraftError[] = [];
  if (draft.language !== "ja" && draft.language !== "en") {
    errors.push({ field: "language", message: "言語は日本語か英語です" });
  }
  if (draft.currency !== "JPY" && draft.currency !== "USD") {
    errors.push({ field: "currency", message: "通貨は JPY か USD です" });
  }
  return errors;
}
