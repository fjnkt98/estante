import {
  normalizeTenantDraft,
  validateProjectDraft,
  validateTenantDraft,
  type ProjectDraft,
  type TenantDraft,
} from "../domain/onboarding";
import type { CreatedTenant, Project, TenancyRepository } from "./ports";

export async function createTenant(repo: TenancyRepository, draft: TenantDraft): Promise<CreatedTenant> {
  const errors = validateTenantDraft(draft);
  if (errors.length > 0) {
    throw new Error(errors[0]?.message ?? "入力が不正です");
  }
  return repo.createTenant(normalizeTenantDraft(draft));
}

export async function createFirstProject(repo: TenancyRepository, tenantId: string, draft: ProjectDraft): Promise<Project> {
  const errors = validateProjectDraft(draft);
  if (errors.length > 0) {
    throw new Error(errors[0]?.message ?? "入力が不正です");
  }
  return repo.createProject(tenantId, { kind: "development", language: draft.language, currency: draft.currency });
}
