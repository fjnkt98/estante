import { normalizeProductDraft, validateProductDraft, type ProductDraft } from "../domain/productDraft";
import type { CatalogRepository, Product } from "./ports";

export async function createProduct(repo: CatalogRepository, tenantId: string, draft: ProductDraft): Promise<Product> {
  const errors = validateProductDraft(draft);
  if (errors.length > 0) {
    throw new Error(errors[0]?.message ?? "入力が不正です");
  }
  return repo.createProduct(tenantId, normalizeProductDraft(draft));
}

export async function listProducts(repo: CatalogRepository, tenantId: string): Promise<Product[]> {
  return repo.listProducts(tenantId);
}
