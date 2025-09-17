import { defaultExclude, defineWorkspace } from "vitest/config";
import tsConfigPaths from "vite-tsconfig-paths";
import { config } from "dotenv";

const workspaces = ["vitest.config.mjs"];

export default defineWorkspace([
    {
        extends: "./ui/vitest.config.mjs",
        plugins: [tsConfigPaths()],
        test: {
            name: "ui",
            passWithNoTests: true,
            coverage: {
                provider: "v8",
                exclude: ["**/tests/**"],
            },
            exclude: [...defaultExclude, "e2e/**"],
            env: {
                ...config({ path: ".env.test" }).parsed,
            },
        },
    },
]);
