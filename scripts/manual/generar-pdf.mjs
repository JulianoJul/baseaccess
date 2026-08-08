#!/usr/bin/env node

import { createServer } from 'node:http';
import { mkdir, readFile, writeFile } from 'node:fs/promises';
import path from 'node:path';
import process from 'node:process';
import { fileURLToPath } from 'node:url';
import { launchChromium } from './navegador.mjs';

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(scriptDir, '../..');
const siteDir = path.resolve(process.env.MANUAL_SITE_DIR || path.join(root, 'build/manual'));
const output = path.resolve(process.env.MANUAL_PDF || path.join(root, 'build/baseaccess-manual.pdf'));
const manualTheme = process.env.MANUAL_TEMA === 'light' ? 'light' : 'dark';
const host = '127.0.0.1';
const expectedChapterCount = 19;
const expectedImageCount = 38;

const mimeTypes = new Map([
  ['.css', 'text/css; charset=utf-8'],
  ['.html', 'text/html; charset=utf-8'],
  ['.js', 'text/javascript; charset=utf-8'],
  ['.png', 'image/png'],
  ['.svg', 'image/svg+xml'],
  ['.woff2', 'font/woff2'],
]);

function staticServer() {
  return createServer(async (request, response) => {
    try {
      const url = new URL(request.url, 'http://localhost');
      let relative = decodeURIComponent(url.pathname).replace(/^\/+/, '');
      if (!relative || relative.endsWith('/')) relative += 'index.html';
      const filename = path.resolve(siteDir, relative);
      if (filename !== siteDir && !filename.startsWith(`${siteDir}${path.sep}`)) throw new Error('ruta no permitida');
      const body = await readFile(filename);
      response.writeHead(200, { 'Content-Type': mimeTypes.get(path.extname(filename)) || 'application/octet-stream' });
      response.end(body);
    } catch {
      response.writeHead(404).end('Not found');
    }
  });
}

function normalizeMetadata(pdf) {
  const fixed = "D:20260101000000+00'00'";
  const binary = pdf.toString('latin1').replace(
    /\/(CreationDate|ModDate) \(([^)]*)\)/g,
    (_match, key, value) => `/${key} (${fixed.slice(0, value.length).padEnd(value.length, '0')})`,
  );
  return Buffer.from(binary, 'latin1');
}

async function main() {
  const server = staticServer();
  await new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(0, host, resolve);
  });
  const address = server.address();
  const baseURL = `http://${host}:${address.port}`;
  const browser = await launchChromium();
  try {
    const page = await browser.newPage({ viewport: { width: 1280, height: 900 }, locale: 'es-VE' });
    await page.goto(`${baseURL}/`, { waitUntil: 'networkidle' });
    const chapterURLs = await page.evaluate(() => {
      const unique = new Set([location.href]);
      for (const link of document.querySelectorAll('nav a.md-nav__link[href]')) {
        const url = new URL(link.href, location.href);
        url.hash = '';
        if (url.origin === location.origin && !url.pathname.includes('/search/')) unique.add(url.href);
      }
      return [...unique];
    });
    if (new Set(chapterURLs).size !== expectedChapterCount) {
      throw new Error(`Se esperaban ${expectedChapterCount} URLs de capítulos únicos; se obtuvieron ${chapterURLs.length}`);
    }
    await page.evaluate(async ({ urls, theme }) => {
      const chapters = [];
      for (const url of urls) {
        const response = await fetch(url);
        if (!response.ok) throw new Error(`Falló la descarga del capítulo ${url}: HTTP ${response.status}`);
        const html = await response.text();
        const parsed = new DOMParser().parseFromString(html, 'text/html');
        const article = parsed.querySelector('.md-content__inner');
        if (!article) throw new Error(`Falta .md-content__inner en ${url}`);
        for (const element of article.querySelectorAll('[src], [href]')) {
          const attribute = element.hasAttribute('src') ? 'src' : 'href';
          const value = element.getAttribute(attribute);
          if (!value || value.startsWith('#')) continue;
          const resolved = new URL(value, url);
          if (attribute === 'src' && theme === 'light' && resolved.pathname.startsWith('/img/')) {
            resolved.pathname = `/img/light/${resolved.pathname.slice('/img/'.length)}`;
          }
          if (attribute === 'href' && resolved.origin === location.origin) element.removeAttribute('href');
          else element.setAttribute(attribute, resolved.href);
        }
        chapters.push(`<section class="manual-chapter">${article.innerHTML}</section>`);
      }
      document.title = 'Manual de usuario de BaseAccess';
      document.body.innerHTML = `<main class="manual-print-book">${chapters.join('')}</main>`;
      const style = document.createElement('style');
      style.textContent = `
        @page { size: A4; margin: 16mm 15mm 18mm; }
        html, body { background: white !important; color: #17202a !important; }
        .manual-print-book { display: block; max-width: none; }
        .manual-chapter { break-before: page; page-break-before: always; }
        .manual-chapter:first-child { break-before: auto; page-break-before: auto; }
        .manual-chapter h1 { color: #0f766e; border-bottom: 2px solid #0f766e; padding-bottom: 0.25em; }
        .manual-chapter h2, .manual-chapter h3 { break-after: avoid; page-break-after: avoid; }
        .manual-chapter table, .manual-chapter pre, .manual-chapter img { break-inside: avoid; page-break-inside: avoid; }
        .manual-chapter img { max-width: 100%; }
        .headerlink, .md-content__button { display: none !important; }
        a { color: #0f766e !important; text-decoration: none; }
      `;
      document.head.appendChild(style);
    }, { urls: chapterURLs, theme: manualTheme });
    const images = page.locator('.manual-chapter img');
    const imageCount = await images.count();
    if (imageCount !== expectedImageCount) {
      throw new Error(`Se esperaban exactamente ${expectedImageCount} imágenes de contenido; se obtuvieron ${imageCount}`);
    }
    const imageSrcs = await images.evaluateAll(nodes => nodes.map(img => (img.currentSrc || img.src).split('/').pop()));
    const duplicates = imageSrcs.filter((src, index) => imageSrcs.indexOf(src) !== index);
    if (duplicates.length) {
      throw new Error(`Imágenes reutilizadas entre capítulos: ${[...new Set(duplicates)].join(', ')}`);
    }
    await page.emulateMedia({ media: 'print' });
    await page.evaluate(async () => {
      await document.fonts?.ready;
      await Promise.all([...document.images].map(image => {
        const src = image.currentSrc || image.src;
        return new Promise((resolve, reject) => {
          image.addEventListener('load', resolve, { once: true });
          image.addEventListener('error', () => reject(new Error(`Falló la carga de imagen ${src}`)), { once: true });
          if (image.complete) {
            if (image.naturalWidth === 0) reject(new Error(`Falló la carga de imagen ${src}`));
            else resolve();
          }
        });
      }));
    });
    const pdf = await page.pdf({
      format: 'A4',
      printBackground: true,
      preferCSSPageSize: true,
      displayHeaderFooter: true,
      headerTemplate: '<span></span>',
      footerTemplate: '<div style="font-size:8px;color:#64748b;width:100%;text-align:center"><span class="pageNumber"></span> / <span class="totalPages"></span></div>',
      margin: { top: '16mm', right: '15mm', bottom: '18mm', left: '15mm' },
    });
    await mkdir(path.dirname(output), { recursive: true });
    await writeFile(output, normalizeMetadata(pdf));
    console.log(`PDF multipagina (${chapterURLs.length} capitulos, tema ${manualTheme}): ${output}`);
  } finally {
    await browser.close();
    await new Promise(resolve => server.close(resolve));
  }
}

await main();
