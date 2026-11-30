#!/usr/bin/env node
// Browser-level verification of the reader shell (advisories R2-7/R3-005).
//
// Unlike the L1 template assertions, this file drives the rendered artifact
// in a real Chrome: the checks below observe computed styles and live DOM
// behavior, not template substrings. The bash wrapper resolves the Chrome
// executable and the mermaid-cli puppeteer installation, renders the fixture
// through the public CLI, and passes both paths in.
//
// Environment:
//   READER_ARTIFACT      path to the rendered reader artifact (file:// or URL)
//   READER_CHROME        path to a Chrome/Chromium executable
//   PUPPETEER_BASE       directory that contains the puppeteer package
//
// Output: one JSON object per line, {"name","ok","detail"} per check, then a
// final line {"summary":{"passed":N,"failed":M}}. Exit code 0 only when no
// check failed.
import { createRequire } from 'module';

const artifact = process.env.READER_ARTIFACT;
const chrome = process.env.READER_CHROME;
const puppeteerBase = process.env.PUPPETEER_BASE;
if (!artifact || !chrome || !puppeteerBase) {
  console.error('READER_ARTIFACT, READER_CHROME and PUPPETEER_BASE are required');
  process.exit(2);
}

const require = createRequire(puppeteerBase + '/');
const puppeteer = require('puppeteer');

const results = [];
function check(name, ok, detail) {
  results.push({ name, ok: !!ok, detail: detail === undefined ? '' : String(detail) });
  console.log(JSON.stringify({ name, ok: !!ok, detail: detail === undefined ? '' : String(detail) }));
}

const browser = await puppeteer.launch({
  headless: true,
  executablePath: chrome,
  args: ['--no-sandbox'],
});
const page = await browser.newPage();
const pageErrors = [];
page.on('pageerror', (e) => pageErrors.push(String(e)));

const url = artifact.startsWith('http') ? artifact : 'file://' + artifact;

// --- desktop arrangement ---
await page.setViewport({ width: 1440, height: 900 });
await page.goto(url, { waitUntil: 'networkidle0' });
await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'light'));

const sidebar = await page.evaluate(() => {
  const sb = document.querySelector('.sidebar');
  const r = sb.getBoundingClientRect();
  return { top: r.top, height: r.height };
});
check('sidebar starts at the viewport top', sidebar.top === 0, `top=${sidebar.top}`);

const barPos = await page.evaluate(() => {
  const bar = document.querySelector('.reader-bar').getBoundingClientRect();
  const content = document.querySelector('.content').getBoundingClientRect();
  return { barX: bar.x, barW: bar.width, contentX: content.x, contentW: content.width };
});
check('reading bar lives inside the content column',
  barPos.barX >= barPos.contentX - 1 && barPos.barW <= barPos.contentW + 1, JSON.stringify(barPos));

const foldInside = await page.evaluate(() => {
  const sb = document.querySelector('.sidebar');
  const btn = sb.querySelector('.sidebar-fold');
  const mast = sb.querySelector('.masthead');
  return btn && mast && sb.contains(btn) && sb.contains(mast) &&
    (btn.compareDocumentPosition(mast) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;
});
check('fold button sits inside the sidebar before the masthead', foldInside);

const expandHiddenBefore = await page.evaluate(() => document.querySelector('.expand-sidebar').hidden);
check('expand icon hidden while the sidebar is visible', expandHiddenBefore === true);

// fold -> single column, expand icon appears, content reclaims the width
await page.click('.sidebar-fold');
await page.evaluate(() => new Promise((r) => setTimeout(r, 150)));
const folded = await page.evaluate(() => ({
  sb: getComputedStyle(document.querySelector('.sidebar')).display,
  cols: getComputedStyle(document.querySelector('.layout')).gridTemplateColumns,
  expandVisible: !document.querySelector('.expand-sidebar').hidden,
  mainW: document.querySelector('main').getBoundingClientRect().width,
}));
check('folded: sidebar hidden', folded.sb === 'none', folded.sb);
check('folded: layout collapses to one column', folded.cols.trim().split(' ').length === 1, folded.cols);
check('folded: expand icon appears', folded.expandVisible === true);
check('folded: reading column reclaims the wide measure', folded.mainW > 1000, `width=${Math.round(folded.mainW)}`);

// expand restores the two-column arrangement
await page.click('.expand-sidebar');
await page.evaluate(() => new Promise((r) => setTimeout(r, 150)));
const expanded = await page.evaluate(() => ({
  sb: getComputedStyle(document.querySelector('.sidebar')).display,
  cols: getComputedStyle(document.querySelector('.layout')).gridTemplateColumns,
  expandHidden: document.querySelector('.expand-sidebar').hidden,
}));
check('expanded: sidebar visible again', expanded.sb !== 'none');
check('expanded: two columns again', expanded.cols.trim().split(' ').length === 2, expanded.cols);
check('expanded: expand icon hidden again', expanded.expandHidden === true);

// the stored fold choice survives a reload
await page.click('.sidebar-fold');
await page.evaluate(() => new Promise((r) => setTimeout(r, 100)));
await page.reload({ waitUntil: 'networkidle0' });
const stored = await page.evaluate(() => getComputedStyle(document.querySelector('.sidebar')).display);
check('stored fold choice survives a reload', stored === 'none', stored);
await page.click('.expand-sidebar');

// both palettes react to the theme attribute
await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'dark'));
const darkBody = await page.evaluate(() => getComputedStyle(document.body).backgroundColor);
check('dark theme: body carries the dark desk tone', darkBody === 'rgb(16, 20, 24)', darkBody);
await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'light'));
const lightBody = await page.evaluate(() => getComputedStyle(document.body).backgroundColor);
check('light theme: body carries the light desk tone', lightBody === 'rgb(243, 245, 248)', lightBody);

// --- narrow arrangement: one control per panel, no bar toggle ---
await page.setViewport({ width: 390, height: 844 });
await page.evaluate(() => { try { localStorage.clear(); } catch { /* storage denial is fine */ } });
await page.reload({ waitUntil: 'networkidle0' });
await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'light'));
const narrow = await page.evaluate(() => ({
  layout: getComputedStyle(document.querySelector('.layout')).display,
  sidebar: getComputedStyle(document.querySelector('.sidebar')).display,
  foldBtn: getComputedStyle(document.querySelector('.sidebar-fold')).display,
  bar: getComputedStyle(document.querySelector('.reader-bar')).display,
  contentBg: getComputedStyle(document.querySelector('.content')).backgroundColor,
  drawer: getComputedStyle(document.querySelector('details.toc-drawer')).display,
  hamburger: !!document.querySelector('.reader-bar .sidebar-toggle'),
}));
check('narrow: the document flows first (block layout)', narrow.layout === 'block', narrow.layout);
check('narrow: no sidebar column', narrow.sidebar === 'none', narrow.sidebar);
check('narrow: the desktop fold button does not render', narrow.foldBtn === 'none', narrow.foldBtn);
check('narrow: the reading bar renders', narrow.bar !== 'none');
check('narrow: the reading column keeps the paper sheet', narrow.contentBg === 'rgb(253, 253, 252)', narrow.contentBg);
check('narrow: the contents drawer renders', narrow.drawer !== 'none', narrow.drawer);
check('narrow: no duplicate hamburger in the bar', narrow.hamburger === false);

// the drawer opens from its own native summary, no script needed beyond markup
const before = await page.evaluate(() => document.querySelector('details.toc-drawer').open);
await page.evaluate(() => document.querySelector('details.toc-drawer summary').click());
await page.evaluate(() => new Promise((r) => setTimeout(r, 100)));
const after = await page.evaluate(() => document.querySelector('details.toc-drawer').open);
check('narrow: the drawer opens from its own summary', after === !before, `${before}->${after}`);

// chapter mode is the default shape: exactly one visible chapter
await page.setViewport({ width: 1440, height: 900 });
await page.reload({ waitUntil: 'networkidle0' });
const chapterMode = await page.evaluate(() =>
  Array.from(document.querySelectorAll('#content > section[id]'))
    .filter((s) => getComputedStyle(s).display !== 'none').length);
check('chapter mode shows exactly one chapter', chapterMode === 1, chapterMode);

// the no-JS document hides the script-owned controls entirely
const noJsPage = await browser.newPage();
await noJsPage.setJavaScriptEnabled(false);
await noJsPage.setViewport({ width: 1440, height: 900 });
await noJsPage.goto(url, { waitUntil: 'load' });
const noJs = await noJsPage.evaluate(() => ({
  bar: getComputedStyle(document.querySelector('.reader-bar')).display,
  fold: getComputedStyle(document.querySelector('.sidebar-fold')).display,
  layout: getComputedStyle(document.querySelector('.layout')).gridTemplateColumns,
  tocLinks: document.querySelectorAll('#TOC a').length,
}));
await noJsPage.close();
check('no-JS: the reading bar is hidden', noJs.bar === 'none', noJs.bar);
check('no-JS: the fold button is hidden', noJs.fold === 'none', noJs.fold);
check('no-JS: the two-column book remains navigable', noJs.layout.split(' ').length === 2 && noJs.tocLinks > 0, JSON.stringify(noJs));

check('zero page errors across the whole run', pageErrors.length === 0, pageErrors.join('; ').slice(0, 200));

await browser.close();
const failed = results.filter((r) => !r.ok).length;
console.log(JSON.stringify({ summary: { passed: results.length - failed, failed } }));
process.exit(failed === 0 ? 0 : 1);
