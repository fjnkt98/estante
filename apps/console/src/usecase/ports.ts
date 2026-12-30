export type Product = {
  id: string;
  sku: string;
  name: string;
  priceCents: number;
  currency: string;
};

export type Membership = {
  tenantId: string;
  tenantSlug: string;
  tenantName: string;
  role: string;
};

export type Me = {
  subject: string;
  memberships: Membership[];
};

export type CatalogRepository = {
  listProducts: (tenantId: string) => Promise<Product[]>;
  createProduct: (tenantId: string, input: { sku: string; name: string; priceCents: number; currency: string }) => Promise<Product>;
};

export type SessionRepository = {
  getMe: () => Promise<Me>;
};
