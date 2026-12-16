import { build } from 'esbuild';
import { copyFile, cp, mkdir, rm } from 'node:fs/promises';
import { join } from 'node:path';

// BRW-R01: one shared TypeScript codebase is adapted into Chrome and Firefox MV3 bundles.
const browsers = ['chrome', 'firefox'] as const;

for (const browser of browsers) {
  const outdir = join('dist', browser);
  await rm(outdir, { recursive: true, force: true });
  await mkdir(outdir, { recursive: true });

  await build({
    entryPoints: {
      'content/overlay': 'src/content/overlay.ts',
      'background/index': 'src/background/index.ts',
      'popup/index': 'src/popup/index.ts',
      'options/index': 'src/options/index.ts',
    },
    bundle: true,
    format: 'iife',
    platform: 'browser',
    target: ['chrome110', 'firefox115'],
    outdir,
    minify: true,
    sourcemap: false,
    logLevel: 'warning',
  });

  await copyFile(`manifest.${browser}.json`, join(outdir, 'manifest.json'));
  await cp('static', outdir, { recursive: true });
}
