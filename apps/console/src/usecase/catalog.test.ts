import { describe, expect, it } from "vitest";
import { createProduct } from "./catalog";
import type { CatalogRepository, Product } from "./ports";

function fakeRepo(): CatalogRepository & { created: Product[] } {
  const created: Product[] = [];
  return {
    created,
    async listProducts() {
      return created;
    },
    async createProduct(_tenantId, input) {
      const product = { id: "p1", ...input };
      created.push(product);
      return product;
    },
  };
}

describe("createProduct", () => {
  it("persists a valid draft", async () => {
    const repo = fakeRepo();
    const product = await createProduct(repo, "tenant", {
      sku: " sku-1 ",
      name: " 棚 ",
      priceCents: 300,
      currency: "jpy",
    });
    expect(product.sku).toBe("sku-1");
    expect(product.currency).toBe("JPY");
    expect(repo.created).toHaveLength(1);
  });

  it("does not call the repository for an empty sku", async () => {
    const repo = fakeRepo();
    await expect(
      createProduct(repo, "tenant", { sku: "", name: "棚", priceCents: 1, currency: "JPY" }),
    ).rejects.toThrow("SKU");
    expect(repo.created).toHaveLength(0);
  });
});
