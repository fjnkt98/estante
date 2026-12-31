import { describe, expect, it } from "vitest";
import { createFirstProject, createTenant } from "./onboarding";
import type { CreatedTenant, Project, TenancyRepository } from "./ports";

function fakeRepo(): TenancyRepository & { tenants: CreatedTenant[]; projects: Project[] } {
  const tenants: CreatedTenant[] = [];
  const projects: Project[] = [];
  return {
    tenants,
    projects,
    async createTenant(input) {
      const created = { tenantId: "t1", tenantSlug: "acme", tenantName: input.name, role: "owner" };
      tenants.push(created);
      return created;
    },
    async createProject(_tenantId, input) {
      const project = { id: "p1", ...input };
      projects.push(project);
      return project;
    },
  };
}

describe("createTenant", () => {
  it("creates a tenant from a display name", async () => {
    const repo = fakeRepo();
    const created = await createTenant(repo, { name: " 棚 " });
    expect(created.tenantName).toBe("棚");
    expect(repo.tenants).toHaveLength(1);
  });
});

describe("createFirstProject", () => {
  it("creates a development project", async () => {
    const repo = fakeRepo();
    const project = await createFirstProject(repo, "t1", { language: "en", currency: "USD" });
    expect(project.kind).toBe("development");
    expect(project.language).toBe("en");
    expect(project.currency).toBe("USD");
  });
});
