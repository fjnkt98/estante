import { QueryClient, QueryClientProvider, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { currentAccessToken, userManager } from "../repository/auth";
import { createCatalogRepository, createSessionRepository, createTenancyRepository } from "../repository/http";
import { ConsoleView } from "../presentation/ConsoleView";
import { createProduct, listProducts } from "../usecase/catalog";
import { createFirstProject, createTenant } from "../usecase/onboarding";
import type { ProductDraft } from "../domain/productDraft";
import type { ProjectDraft, TenantDraft } from "../domain/onboarding";

const queryClient = new QueryClient();

export function ConsoleApp() {
  return (
    <QueryClientProvider client={queryClient}>
      <ConsoleContainer />
    </QueryClientProvider>
  );
}

function ConsoleContainer() {
  const [token, setToken] = useState<string | null>(null);
  const catalog = useMemo(() => createCatalogRepository(() => token), [token]);
  const session = useMemo(() => createSessionRepository(() => token), [token]);
  const tenancy = useMemo(() => createTenancyRepository(() => token), [token]);
  const qc = useQueryClient();

  useEffect(() => {
    void currentAccessToken().then(setToken);
  }, []);

  const me = useQuery({
    queryKey: ["me", token],
    queryFn: () => session.getMe(),
    enabled: Boolean(token),
  });
  const membership = me.data?.memberships[0];
  const tenantId = membership?.tenantId ?? "";
  const project = membership?.projects[0];
  const step = !token ? "login" : !me.data ? "loading" : !membership ? "tenant" : !project ? "project" : "catalog";
  const products = useQuery({
    queryKey: ["products", tenantId, token],
    queryFn: () => listProducts(catalog, tenantId),
    enabled: Boolean(token && tenantId && project),
  });
  const productMutation = useMutation({
    mutationFn: (draft: ProductDraft) => createProduct(catalog, tenantId, draft),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["products"] });
    },
  });
  const tenantMutation = useMutation({
    mutationFn: (draft: TenantDraft) => createTenant(tenancy, draft),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["me"] });
    },
  });
  const projectMutation = useMutation({
    mutationFn: (draft: ProjectDraft) => createFirstProject(tenancy, tenantId, draft),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["me"] });
    },
  });

  return (
    <ConsoleView
      signedIn={Boolean(token)}
      subject={me.data?.subject ?? ""}
      tenantName={membership?.tenantName ?? ""}
      projectCurrency={project?.currency ?? "JPY"}
      step={step}
      products={products.data ?? []}
      error={
        productMutation.error?.message ??
        tenantMutation.error?.message ??
        projectMutation.error?.message ??
        me.error?.message ??
        products.error?.message ??
        ""
      }
      onLogin={() => void userManager.signinRedirect()}
      onLogout={() => void userManager.removeUser().then(() => setToken(null))}
      onCreateTenant={(draft) => tenantMutation.mutate(draft)}
      onCreateProject={(draft) => projectMutation.mutate(draft)}
      onCreate={(draft) => productMutation.mutate(draft)}
    />
  );
}
