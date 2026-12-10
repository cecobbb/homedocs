import { mkdirSync, writeFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { defineConfig, type ResolvedConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';

function keepDistGitkeep() {
  let outDir = '';
  return {
    name: 'keep-dist-gitkeep',
    configResolved(config: ResolvedConfig) {
      outDir = resolve(config.root, config.build.outDir);
    },
    closeBundle() {
      if (outDir) {
        mkdirSync(outDir, { recursive: true });
        writeFileSync(resolve(outDir, '.gitkeep'), '');
      }
    },
  };
}

export default defineConfig({
  plugins: [tailwindcss(), svelte(), keepDistGitkeep()],
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    target: 'es2022',
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
});
