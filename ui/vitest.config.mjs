import tsconfigPaths from "vite-tsconfig-paths";
import { defineConfig } from "vitest/config";

export default defineConfig({
    plugins: [tsconfigPaths()],
    test: {
        poolOptions: {
            forks: {
                minForks: 1,
                maxForks: 6,
            },
        },
        testTimeout: 15_000,
    },
    resolve: {
        alias: {
            "@": new URL("./", import.meta.url).pathname,
        },
    },
});
