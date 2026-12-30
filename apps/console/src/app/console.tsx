import { QueryClient, QueryClientProvider, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { currentAccessToken, userManager } from "../repository/auth";
import { createCatalogRepository, createSessionRepository } from "../repository/http";
import { ConsoleView } from "../presentation/ConsoleView";
import { createProduct, listProducts } from "../usecase/catalog";
import type { ProductDraft } from "../domain/productDraft";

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
  const qc = useQueryClient();

  useEffect(() => {
    void currentAccessToken().then(setToken);
  }, []);

  const me = useQuery({
    queryKey: ["me", token],
    queryFn: () => session.getMe(),
    enabled: Boolean(token),
  });
  const tenantId = me.data?.memberships[0]?.tenantId ?? "";
  const products = useQuery({
    queryKey: ["products", tenantId, token],
    queryFn: () => listProducts(catalog, tenantId),
    enabled: Boolean(token && tenantId),
  });
  const mutation = useMutation({
    mutationFn: (draft: ProductDraft) => createProduct(catalog, tenantId, draft),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ["products"] });
    },
  });

  return (
    <ConsoleView
      signedIn={Boolean(token)}
      subject={me.data?.subject ?? ""}
      tenantName={me.data?.memberships[0]?.tenantName ?? ""}
      products={products.data ?? []}
      error={mutation.error?.message ?? me.error?.message ?? products.error?.message ?? ""}
      onLogin={() => void userManager.signinRedirect()}
      onLogout={() => void userManager.removeUser().then(() => setToken(null))}
      onCreate={(draft) => mutation.mutate(draft)}
    />
  );
}
