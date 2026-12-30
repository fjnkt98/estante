/** @type {import("dependency-cruiser").IConfiguration} */
module.exports = {
  forbidden: [
    {
      name: "domain-no-io",
      from: { path: "^src/domain" },
      to: { path: "^src/(usecase|presentation|repository)|@estante/client|oidc-client-ts" },
    },
    {
      name: "usecase-no-ui-or-client",
      from: { path: "^src/usecase" },
      to: { path: "^src/(presentation|repository)|react|@tanstack|@estante/client" },
    },
    {
      name: "presentation-no-client",
      from: { path: "^src/presentation" },
      to: { path: "^src/(repository|usecase)|@estante/client" },
    },
    {
      name: "repository-no-ui",
      from: { path: "^src/repository" },
      to: { path: "^src/(usecase|presentation)|react|@tanstack" },
    },
  ],
};
