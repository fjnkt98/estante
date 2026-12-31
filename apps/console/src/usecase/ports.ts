export type Product = {
  id: string;
  sku: string;
  name: string;
  priceCents: number;
  currency: string;
};

export type Project = {
  id: string;
  kind: string;
  language: string;
  currency: string;
};

export type Membership = {
  tenantId: string;
  tenantSlug: string;
  tenantName: string;
  role: string;
  projects: Project[];
};

export type Me = {
  subject: string;
  memberships: Membership[];
};

export type CreatedTenant = {
  tenantId: string;
  tenantSlug: string;
  tenantName: string;
  role: string;
};

export type CatalogRepository = {
  listProducts: (tenantId: string) => Promise<Product[]>;
  createProduct: (tenantId: string, input: { sku: string; name: string; priceCents: number; currency: string }) => Promise<Product>;
};

export type SessionRepository = {
  getMe: () => Promise<Me>;
};

export type TenancyRepository = {
  createTenant: (input: { name: string }) => Promise<CreatedTenant>;
  createProject: (tenantId: string, input: { kind: string; language: string; currency: string }) => Promise<Project>;
};
