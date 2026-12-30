export type ProductDraft = {
  sku: string;
  name: string;
  priceCents: number;
  currency: string;
};

export type DraftError = {
  field: "sku" | "name" | "priceCents" | "currency";
  message: string;
};

export function validateProductDraft(draft: ProductDraft): DraftError[] {
  const errors: DraftError[] = [];
  if (draft.sku.trim() === "") {
    errors.push({ field: "sku", message: "SKU を入力してください" });
  }
  if (draft.name.trim() === "") {
    errors.push({ field: "name", message: "商品名を入力してください" });
  }
  if (!Number.isInteger(draft.priceCents) || draft.priceCents < 0) {
    errors.push({ field: "priceCents", message: "価格は 0 以上の整数です" });
  }
  if (draft.currency.trim().length !== 3) {
    errors.push({ field: "currency", message: "通貨は 3 文字です" });
  }
  return errors;
}

export function normalizeProductDraft(draft: ProductDraft): ProductDraft {
  return {
    sku: draft.sku.trim(),
    name: draft.name.trim(),
    priceCents: draft.priceCents,
    currency: draft.currency.trim().toUpperCase(),
  };
}
