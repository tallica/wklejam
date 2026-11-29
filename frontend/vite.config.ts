import { writeFileSync } from "node:fs";
import { join, relative } from "node:path";
import { defineConfig, type Plugin } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import wails from "@wailsio/runtime/plugins/vite";

// Lists the npm packages a production build pulls in, for scripts/notices.sh.
function bundledPackages(): Plugin {
  return {
    name: "bundled-packages",
    apply: "build",
    generateBundle() {
      const dirs = new Set<string>();
      for (const id of this.getModuleIds()) {
        const m = id.match(/^(.*\/node_modules\/(?:@[^/]+\/)?[^/]+)\//);
        if (m) dirs.add(relative(import.meta.dirname, m[1]));
      }
      writeFileSync(
        join(import.meta.dirname, "bundled-packages.txt"),
        [...dirs]
          .sort()
          .map((d) => d + "\n")
          .join(""),
      );
    },
  };
}

export default defineConfig({
  server: {
    host: "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
  },
  plugins: [svelte(), wails("./bindings"), bundledPackages()],
  // Shiki's largest grammars (cpp, emacs-lisp) are ~790 kB, loaded only on use.
  build: { chunkSizeWarningLimit: 800 },
});
