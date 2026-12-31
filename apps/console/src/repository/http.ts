import {
  catalogServiceCreateProduct,
  catalogServiceListProducts,
  tenancyServiceCreateProject,
  tenancyServiceCreateTenant,
  tenancyServiceGetMe,
} from "@estante/client";
import type { CatalogRepository, SessionRepository, TenancyRepository } from "../usecase/ports";

function authHeaders(token: string, tenantId?: string): HeadersInit {
  const headers: Record<string, string> = {
    Authorization: `Bearer ${token}`,
  };
  if (tenantId) {
    headers["X-Estante-Tenant-Id"] = tenantId;
  }
  return headers;
}

export function createCatalogRepository(getToken: () => string | null): CatalogRepository {
  return {
    async listProducts(tenantId) {
      const token = getToken();
      if (!token) {
        throw new Error("ログインが必要です");
      }
      const res = await catalogServiceListProducts(undefined, { headers: authHeaders(token, tenantId) });
      if (res.status !== 200) {
        throw new Error("商品一覧を取得できませんでした");
      }
      return (res.data.products ?? []).map((p) => ({
        id: p.id ?? "",
        sku: p.sku ?? "",
        name: p.name ?? "",
        priceCents: Number(p.priceCents ?? 0),
        currency: p.currency ?? "",
      }));
    },
    async createProduct(tenantId, input) {
      const token = getToken();
      if (!token) {
        throw new Error("ログインが必要です");
      }
      const res = await catalogServiceCreateProduct(
        {
          sku: input.sku,
          name: input.name,
          priceCents: String(input.priceCents),
          currency: input.currency,
        },
        { headers: authHeaders(token, tenantId) },
      );
      if (res.status !== 200) {
        throw new Error("商品を作成できませんでした");
      }
      return {
        id: res.data.id ?? "",
        sku: res.data.sku ?? "",
        name: res.data.name ?? "",
        priceCents: Number(res.data.priceCents ?? 0),
        currency: res.data.currency ?? "",
      };
    },
  };
}

export function createSessionRepository(getToken: () => string | null): SessionRepository {
  return {
    async getMe() {
      const token = getToken();
      if (!token) {
        throw new Error("ログインが必要です");
      }
      const res = await tenancyServiceGetMe({ headers: authHeaders(token) });
      if (res.status !== 200) {
        throw new Error("ログイン情報を取得できませんでした");
      }
      return {
        subject: res.data.subject ?? "",
        memberships: (res.data.memberships ?? []).map((m) => ({
          tenantId: m.tenantId ?? "",
          tenantSlug: m.tenantSlug ?? "",
          tenantName: m.tenantName ?? "",
          role: m.role ?? "",
          projects: (m.projects ?? []).map((project) => ({
            id: project.id ?? "",
            kind: project.kind ?? "",
            language: project.language ?? "",
            currency: project.currency ?? "",
          })),
        })),
      };
    },
  };
}

export function createTenancyRepository(getToken: () => string | null): TenancyRepository {
  return {
    async createTenant(input) {
      const token = getToken();
      if (!token) {
        throw new Error("ログインが必要です");
      }
      const res = await tenancyServiceCreateTenant({ name: input.name }, { headers: authHeaders(token) });
      if (res.status !== 200) {
        throw new Error("テナントを作成できませんでした");
      }
      return {
        tenantId: res.data.tenantId ?? "",
        tenantSlug: res.data.tenantSlug ?? "",
        tenantName: res.data.tenantName ?? "",
        role: res.data.role ?? "",
      };
    },
    async createProject(tenantId, input) {
      const token = getToken();
      if (!token) {
        throw new Error("ログインが必要です");
      }
      const res = await tenancyServiceCreateProject(
        { kind: input.kind, language: input.language, currency: input.currency },
        { headers: authHeaders(token, tenantId) },
      );
      if (res.status !== 200) {
        throw new Error("Project を作成できませんでした");
      }
      return {
        id: res.data.id ?? "",
        kind: res.data.kind ?? "",
        language: res.data.language ?? "",
        currency: res.data.currency ?? "",
      };
    },
  };
}
