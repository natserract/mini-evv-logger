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
    envPrefix: ["VITE_", "GEOCODE_"], // Allow GEOCODE_ prefix for env variables
    resolve: {
        alias: {
            "@": new URL("./", import.meta.url).pathname,
        },
    },
});
