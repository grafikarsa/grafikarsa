import { defineConfig } from "orval";

export default defineConfig({
  web: {
    input: "../../packages/contracts/openapi.yaml",
    output: {
      mode: "tags-split",
      target: "lib/api/gen/endpoints",
      schemas: "lib/api/gen/model",
      client: "react-query",
      httpClient: "fetch",
      clean: true,
      override: {
        mutator: {
          path: "./lib/api/fetcher.ts",
          name: "customFetch",
        },
      },
    },
  },
});
