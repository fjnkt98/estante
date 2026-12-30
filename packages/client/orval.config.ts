import { defineConfig } from "orval";

export default defineConfig({
  estante: {
    input: "../../api/gen/openapi/estante.swagger.json",
    output: {
      mode: "single",
      target: "./src/generated/estante.ts",
      client: "fetch",
      baseUrl: "http://localhost:8080",
    },
  },
});
