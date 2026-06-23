#!/usr/bin/env node
// Cross-platform replacement for web/build.sh, xess/build.sh and
// lib/challenge/preact/build.sh so that assets can be built on Windows.
//
// Usage:
//   node build-assets.mjs            # build everything (web + xess + preact)
//   node build-assets.mjs web        # only web/static
//   node build-assets.mjs xess       # only xess.min.css
//   node build-assets.mjs preact     # only lib/challenge/preact/static
//
// zstd (.zst) variants are skipped: Node has no built-in zstd support and the
// Go side serves them opportunistically only when they exist.

import { build } from "esbuild";
import { promises as fs } from "node:fs";
import { dirname, join, relative, sep } from "node:path";
import { fileURLToPath } from "node:url";
import { promisify } from "node:util";
import zlib from "node:zlib";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const root = dirname(fileURLToPath(import.meta.url));

const gzip = promisify(zlib.gzip);
const brotli = promisify(zlib.brotliCompress);

const LICENSE = (extra) => `/*
@licstart  The following is the entire license notice for the
JavaScript code in this page.

Copyright (c) 2025 Xe Iaso <xe.iaso@techaro.lol>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.

${extra}@licend  The above is the entire license notice
for the JavaScript code in this page.
*/`;

const WEB_LICENSE = LICENSE(`Includes code from https://github.com/aws/aws-sdk-js-crypto-helpers which is
used under the terms of the Apache 2 license.

`);

const PREACT_LICENSE = LICENSE(`Includes code from https://www.npmjs.com/package/preact which is used under
the terms of the MIT license.

Includes code from https://github.com/aws/aws-sdk-js-crypto-helpers which is
used under the terms of the Apache 2 license.

`);

async function* walk(dir) {
  for (const entry of await fs.readdir(dir, { withFileTypes: true })) {
    const p = join(dir, entry.name);
    if (entry.isDirectory()) yield* walk(p);
    else yield p;
  }
}

async function precompress(file) {
  const data = await fs.readFile(file);
  await fs.writeFile(`${file}.gz`, await gzip(data, { level: 9 }));
  await fs.writeFile(
    `${file}.br`,
    await brotli(data, {
      params: {
        [zlib.constants.BROTLI_PARAM_QUALITY]: zlib.constants.BROTLI_MAX_QUALITY,
        [zlib.constants.BROTLI_PARAM_SIZE_HINT]: data.length,
      },
    }),
  );
}

async function buildWeb() {
  const webDir = join(root, "web");

  // copy localization files into the static directory
  const localesSrc = join(root, "lib", "localization", "locales");
  const localesDst = join(webDir, "static", "locales");
  await fs.mkdir(localesDst, { recursive: true });
  for (const f of await fs.readdir(localesSrc)) {
    if (f.endsWith(".json")) {
      await fs.copyFile(join(localesSrc, f), join(localesDst, f));
    }
  }

  const jsDir = join(webDir, "js");
  for await (const file of walk(jsDir)) {
    if (!file.endsWith(".ts") && !file.endsWith(".mjs")) continue;

    const rel = relative(webDir, file).split(sep).join("/");
    const out = join(
      webDir,
      "static",
      (file.endsWith(".ts") ? rel.replace(/\.ts$/, ".mjs") : rel)
        .split("/")
        .join(sep),
    );
    await fs.mkdir(dirname(out), { recursive: true });

    await build({
      entryPoints: [file],
      outfile: out,
      bundle: true,
      minify: true,
      sourcemap: true,
      banner: { js: WEB_LICENSE },
      logLevel: "warning",
    });
    await precompress(out);
    console.log(`web: ${rel} -> ${relative(root, out)}`);
  }
}

async function buildXess() {
  const postcss = require("postcss");
  const xessDir = join(root, "xess");
  const config = require(join(xessDir, "postcss.config.js"));

  const from = join(xessDir, "xess.css");
  const to = join(xessDir, "xess.min.css");
  const css = await fs.readFile(from, "utf8");
  const result = await postcss(config.plugins).process(css, { from, to });
  await fs.writeFile(to, result.css);
  console.log("xess: xess.css -> xess.min.css");
}

async function buildPreact() {
  const preactDir = join(root, "lib", "challenge", "preact");
  const jsDir = join(preactDir, "js");
  await fs.mkdir(join(preactDir, "static"), { recursive: true });

  for (const f of await fs.readdir(jsDir)) {
    if (!f.endsWith(".tsx")) continue;
    const out = join(preactDir, "static", f.replace(/\.tsx$/, ".js"));
    await build({
      entryPoints: [join(jsDir, f)],
      outfile: out,
      bundle: true,
      minify: true,
      banner: { js: PREACT_LICENSE },
      logLevel: "warning",
    });
    console.log(`preact: js/${f} -> ${relative(root, out)}`);
  }
}

const targets = process.argv.slice(2);
const all = targets.length === 0;

try {
  if (all || targets.includes("preact")) await buildPreact();
  if (all || targets.includes("web")) await buildWeb();
  if (all || targets.includes("xess")) await buildXess();
} catch (err) {
  console.error(err);
  process.exit(1);
}
