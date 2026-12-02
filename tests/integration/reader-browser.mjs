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
// Arguments: artifacts for explicit default, technical-compact, reading-comfortable,
// field-guide, one custom stylesheet, and two custom stylesheets.
//
// Output: one JSON object per line, {"name","ok","detail"} per check, then a
// final line {"summary":{"passed":N,"failed":M}}. Exit code 0 only when no
// check failed.
import { createRequire } from 'module';
import { setTimeout as delay } from 'node:timers/promises';
import { pathToFileURL } from 'url';

const artifact = process.env.READER_ARTIFACT;
const chrome = process.env.READER_CHROME;
const puppeteerBase = process.env.PUPPETEER_BASE;
const [presetDefault, presetCompact, presetComfortable, presetFieldGuide, cssOne, cssTwo] = process.argv.slice(2);
if (![artifact, chrome, puppeteerBase, presetDefault, presetCompact, presetComfortable, presetFieldGuide, cssOne, cssTwo].every(Boolean)) {
  console.error('READER_ARTIFACT, READER_CHROME, PUPPETEER_BASE and six variant artifact paths are required');
  process.exit(2);
}
const artifactUrl = (path) => path.startsWith('http') ? path : pathToFileURL(path).href;

// PUPPETEER_BASE names the directory that CONTAINS the puppeteer package
// (the mermaid-cli global install's node_modules, or any node_modules);
// resolution anchors on that package's manifest, so pointing at the
// puppeteer package directory itself is not supported.
const puppeteer = createRequire(puppeteerBase + '/puppeteer/package.json')('puppeteer');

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

const url = artifactUrl(artifact);
const networkRequests = [];
if (url.startsWith('file:')) {
  await page.setRequestInterception(true);
  page.on('request', (request) => {
    if (/^https?:/i.test(request.url())) {
      networkRequests.push(request.url());
      return request.abort();
    }
    return request.continue();
  });
}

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

// Pagers (#276): the chapter view keeps the footer pager and adds a compact
// header pager as the chapter's first element; the full view hides every pager.
const pagerChapterView = await page.evaluate(() => {
  const section = document.querySelector('#content > section[id]');
  const top = section.querySelector('.pager-top');
  return {
    topIsFirstChild: !!top && top === section.firstElementChild,
    count: section.querySelectorAll('.pager').length,
    topShown: !!top && getComputedStyle(top).display !== 'none',
    prevUnavailable: !!top && !!top.querySelector('a.prev.unavailable'),
    nextHref: top && top.querySelector('a.next') && top.querySelector('a.next').getAttribute('href'),
  };
});
check('chapter view: compact header pager opens the chapter',
  pagerChapterView.topIsFirstChild && pagerChapterView.topShown, JSON.stringify(pagerChapterView));
check('chapter view: header and footer pager coexist on the chapter',
  pagerChapterView.count === 2, String(pagerChapterView.count));
check('chapter view: header pager carries the prev/next destinations',
  pagerChapterView.prevUnavailable && (pagerChapterView.nextHref || '').startsWith('#'),
  JSON.stringify(pagerChapterView));

await page.click('.mode-toggle');
const pagersFullView = await page.evaluate(() =>
  Array.from(document.querySelectorAll('#content .pager'))
    .map((p) => getComputedStyle(p).display));
check('full view: every chapter pager is hidden',
  pagersFullView.length > 0 && pagersFullView.every((d) => d === 'none'),
  JSON.stringify(pagersFullView));
// In full view the paged separation is replaced by one full-width hairline
// between chapters (#276).
const separatorFullView = await page.evaluate(() => {
  const first = document.querySelector('#content > section[id]');
  const later = document.querySelectorAll('#content > section[id]')[1];
  const s = getComputedStyle(later);
  return {
    later: s.borderTopStyle + ' ' + s.borderTopWidth,
    laterPad: parseFloat(s.paddingTop),
    first: getComputedStyle(first).borderTopStyle,
  };
});
check('full view: a hairline separates later chapters, the first stays clean',
  separatorFullView.later === 'solid 1px' && separatorFullView.first === 'none',
  JSON.stringify(separatorFullView));
await page.click('.mode-toggle');
const pagerRestored = await page.evaluate(() =>
  getComputedStyle(document.querySelector('#content .pager-top')).display);
check('chapter view restored: the header pager returns',
  pagerRestored !== 'none', pagerRestored);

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

// Compare actual painted colors, not theme tokens. Composite each foreground
// over its element's background and then through its ancestors' opacity groups.
async function measureContrast(target, probes, { backgrounds = true } = {}) {
  return target.evaluate(({ probes, backgrounds }) => {
    const canvas = document.createElement('canvas').getContext('2d', { willReadFrequently: true });
    const rgba = (color) => {
      canvas.clearRect(0, 0, 1, 1);
      canvas.fillStyle = color;
      canvas.fillRect(0, 0, 1, 1);
      const [r, g, b, a] = canvas.getImageData(0, 0, 1, 1).data;
      return [r, g, b, a / 255];
    };
    function over([r, g, b, a], under) {
      const remaining = under[3] * (1 - a);
      const alpha = a + remaining;
      return alpha ? [r, g, b].map((c, i) => (c * a + under[i] * remaining) / alpha).concat(alpha) : under;
    }
    function paint(node, layer = [0, 0, 0, 0]) {
      for (; node; node = node.parentElement) {
        const style = getComputedStyle(node);
        if (backgrounds) layer = over(layer, rgba(style.backgroundColor));
        layer[3] *= Number(style.opacity);
      }
      return over(layer, [255, 255, 255, 1]);
    }
    const luminance = (rgb) => rgb.slice(0, 3).map((c) => c / 255)
      .map((v) => v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4)
      .reduce((sum, v, i) => sum + v * [0.2126, 0.7152, 0.0722][i], 0);
    function ratio(a, b) {
      const x = luminance(a), y = luminance(b);
      return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
    }
    return probes.map(([selector, part]) => [...document.querySelectorAll(selector)].flatMap((node) => {
      const style = getComputedStyle(node);
      if (!node.getClientRects().length || style.visibility !== 'visible') return [];
      const bg = paint(node);
      if (part === 'border') {
        if (style.borderTopStyle === 'none' || !parseFloat(style.borderTopWidth)) return [1];
        const border = paint(node, rgba(style.borderTopColor));
        return [Math.min(ratio(border, bg), ratio(border, paint(node.parentElement)))];
      }
      const foreground = part ? getComputedStyle(node, part) : style;
      const ink = rgba(foreground.color);
      if (part) ink[3] *= Number(foreground.opacity);
      return [ratio(paint(node, ink), bg)];
    }));
  }, { probes, backgrounds });
}

const controlProbes = [
  ['search placeholder', '.search input', '::placeholder', 4.5, 1],
  ['search field boundary', '.search input', 'border', 3, 1],
  ['chapter pager labels', 'main .pager .label', null, 4.5, 4],
  ['chapter pager link destinations', 'main .pager [href] .dest', null, 4.5, 2],
  ['desktop contents label', '.sidebar .toc-title', null, 4.5, 1],
];
async function checkControlContrast(name, mode) {
  const readings = await measureContrast(page, controlProbes.map(([, selector, part]) => [selector, part]));
  controlProbes.forEach(([label, , , minimum, count], i) => {
    const ratios = readings[i];
    check(`${name} ${mode}: ${label} meets AA`,
      ratios.length === count && ratios.every((value) => value >= minimum),
      ratios.map((value) => value.toFixed(2)).join(', '));
  });
}

const wideTable = 'main table:has(caption)';
async function checkExplicitDarkPrint(name) {
  await page.setViewport({ width: 720, height: 900 });
  await page.emulateMediaType('print');
  const chapterCount = () => page.$$eval('main > section[id] > h1', (headings) =>
    headings.filter((heading) => heading.getBoundingClientRect().height > 0).length);
  const chapterPrint = await chapterCount();
  check(`${name} print: chapter view still prints only the current chapter`, chapterPrint === 1, chapterPrint);
  await page.emulateMediaType('screen');
  await page.click('.mode-toggle');
  await page.emulateMediaType('print');
  const state = await page.evaluate(() => ({
    theme: document.documentElement.dataset.theme,
    stored: localStorage.getItem('skelepress-theme'),
    paper: ['body', '.content', '.content-title'].map((selector) =>
      getComputedStyle(document.querySelector(selector)).backgroundColor),
    nav: [...document.querySelectorAll('.sidebar, .reader-bar, .toc-drawer, .skip-link, .pager')]
      .filter((node) => node.getClientRects().length).map((node) => node.className),
  }));
  const text = await measureContrast(page, [['main h1, main p, main p a, main td, main code']], { backgrounds: false });
  check(`${name} print: explicitly stored dark text meets AA with backgrounds off`,
    state.theme === 'dark' && state.stored === 'dark' && text[0].length > 0 && text[0].every((r) => r >= 4.5),
    JSON.stringify({ theme: state.theme, stored: state.stored, minimum: Math.min(...text[0]).toFixed(2) }));
  check(`${name} print: paper is white and reader navigation takes no space`,
    state.paper.every((color) => color === 'rgb(255, 255, 255)') && state.nav.length === 0, JSON.stringify(state));
  const fullPrint = await chapterCount();
  check(`${name} print: full view keeps both chapters`, fullPrint === 2, fullPrint);

  const table = await page.$eval(wideTable, (node) => ({
    columns: [...node.rows].map((row) => row.cells.length),
    last: node.rows[0].cells[9]?.textContent,
    right: node.getBoundingClientRect().right,
    bookRight: node.closest('main').getBoundingClientRect().right,
    clipped: [...node.querySelectorAll('th, td')].filter((cell) => cell.scrollWidth > cell.clientWidth + 1)
      .map((cell) => cell.textContent),
  }));
  check(`${name} print: all ten table columns fit without clipping`,
    table.columns.length === 3 && table.columns.every((n) => n === 10) && table.last === 'Retention' &&
      table.right <= table.bookRight + 1 && table.clipped.length === 0, JSON.stringify(table));

  const simple = await page.$eval('main .reader-table-scroll > table:not(:has(caption))', (source) => {
    // Reuse Pandoc's simple table without adding Markdown column-width hints.
    const wrapper = source.parentElement.cloneNode(true);
    const table = wrapper.querySelector('table');
    const [identifier, status] = table.tBodies[0].rows[0].cells;
    const token = document.createElement('span');
    token.style.whiteSpace = 'nowrap';
    token.textContent = 'build-0123456789abcdef-0123456789abcdef-0123456789abcdef';
    identifier.replaceChildren(token);
    status.textContent = 'Ready';
    source.parentElement.after(wrapper);
    const id = token.getBoundingClientRect();
    const range = document.createRange();
    range.selectNodeContents(status);
    const ready = range.getBoundingClientRect();
    const box = table.getBoundingClientRect();
    const book = source.closest('main').getBoundingClientRect();
    const split = status.getBoundingClientRect().left;
    wrapper.remove();
    return { idRight: id.right, statusLeft: ready.left, split, idWidth: id.width, statusWidth: ready.width,
      fits: box.width > 0 && box.left >= book.left - 1 && box.right <= book.right + 1 && ready.right <= box.right + 1 };
  });
  check(`${name} print: a no-wrap identifier fits without invading the status column`,
    simple.fits && simple.idWidth > 0 && simple.statusWidth > 0 &&
      simple.idRight <= simple.split + 1 && simple.idRight <= simple.statusLeft, JSON.stringify(simple));

  await page.emulateMediaType('screen');
  await page.click('.mode-toggle');
  await page.setViewport({ width: 1440, height: 900 });
}

async function checkMobileWideContent(name, path, js) {
  const mobile = await browser.newPage();
  await mobile.setJavaScriptEnabled(js);
  await mobile.setViewport({ width: 390, height: 844, isMobile: true, hasTouch: true });
  await mobile.goto(artifactUrl(path), { waitUntil: 'load' });
  if (js && await mobile.$('main.chapter-mode')) await mobile.click('.mode-toggle');
  const label = `${name} mobile ${js ? 'with JS' : 'without JS'}`;
  const layout = await mobile.$eval(wideTable, (table) => {
    const wrapper = table.parentElement;
    const box = wrapper.getBoundingClientRect();
    const last = table.rows[0].cells[9];
    return {
      viewport: innerWidth, document: document.documentElement.scrollWidth,
      wrapper: [box.left, box.right], overflow: getComputedStyle(wrapper).overflowX,
      scrollRange: wrapper.scrollWidth - wrapper.clientWidth, tabIndex: wrapper.tabIndex,
      semanticTable: getComputedStyle(table).display === 'table' && last?.tagName === 'TH' &&
        table.rows.length === 3 && [...table.rows].every((row) => row.cells.length === 10),
      caption: table.caption?.textContent.trim(),
    };
  });
  check(`${label}: ten-column table retains its native table and caption`,
    layout.semanticTable && layout.caption === 'Peer health readings', JSON.stringify(layout));
  check(`${label}: table scrolls locally inside the 390px viewport`,
    layout.viewport === 390 && layout.document === 390 && layout.wrapper[0] >= 0 && layout.wrapper[1] <= 390 &&
      ['auto', 'scroll'].includes(layout.overflow) && layout.scrollRange > 0, JSON.stringify(layout));

  await checkTableKeyboard(mobile, label, layout.scrollRange, layout.tabIndex);
  const json = await mobile.$eval('main pre.json', (pre) => {
    pre.scrollLeft = pre.scrollWidth;
    return { left: pre.scrollLeft, right: pre.getBoundingClientRect().right, viewport: innerWidth };
  });
  check(`${label}: wide JSON still scrolls locally`, json.left > 0 && json.right <= json.viewport, JSON.stringify(json));
  await mobile.close();
}

async function checkTableKeyboard(mobile, label, scrollRange, tabIndex) {
  // Tab from the preceding link, then use real keys to reach the final cell.
  await mobile.focus('main p a[href="#getting-started"]');
  await mobile.keyboard.press('Tab');
  const position = () => mobile.$eval(wideTable, (table) => {
    const wrapper = table.parentElement;
    const last = table.rows[2].cells[9];
    return { focused: document.activeElement === wrapper, left: wrapper.scrollLeft,
      right: last?.getBoundingClientRect().right, clip: wrapper.getBoundingClientRect().right,
      value: last?.textContent };
  });
  let reached = await position();
  while (reached.focused && reached.left < scrollRange - 1) {
    // Wait for native scroll animation from Node; page timers are off in no-JS mode.
    const next = Math.min(scrollRange - 1, reached.left + 15);
    await mobile.keyboard.press('ArrowRight');
    for (let frame = 0; reached.left < next && frame < 20; frame++) {
      await delay(50);
      reached = await position();
    }
    if (reached.left < next) break;
  }
  check(`${label}: Tab and arrow keys reveal the final table cell`,
    reached.focused && tabIndex === 0 && reached.left > 0 && reached.right <= reached.clip + 1 && reached.value === '7d',
    JSON.stringify(reached));
}

const paletteTokens = ['ink', 'paper', 'page-bg', 'toc-hover', 'accent', 'rule', 'code-bg'];
const lightPalette = '#1f2933 #fdfdfc #f3f5f8 #e7ecf2 #35619c #d9d9d4 #f4f4f0';
const darkPalettes = {
  'technical-compact': '#dbe4ee #1a2028 #131820 #232d3a #96c1f5 #2f3a47 #212a35',
  'reading-comfortable': '#e4dace #26221e #1e1b18 #342c25 #dbb28a #494038 #302923',
};
const rgb = (hex) => 'rgb(' + hex.slice(1).match(/../g).map((part) => parseInt(part, 16)).join(', ') + ')';
const chapter = 'main > section:first-of-type';
const contentLink = `${chapter} p a[href]`;
const contentProbes = [
  ['body text', `${chapter} p`],
  ['link text', contentLink],
  ['inline code', `${chapter} p code`],
  ['block code', `${chapter} pre code`],
];
async function checkContentContrast(name, mode) {
  const readings = await measureContrast(page, contentProbes.map(([, selector]) => [selector]));
  contentProbes.forEach(([label], i) => {
    const ratios = readings[i];
    check(`${name} ${mode}: rendered ${label} meets AA (≥4.5:1)`,
      ratios.length > 0 && ratios.every((value) => value >= 4.5),
      ratios.map((value) => value.toFixed(2)).join(', '));
  });
}

async function checkPresetPalette(name, stage, expected, choice = null, systemDark = false) {
  const actual = await page.evaluate(({ tokens, chapter }) => {
    const root = document.documentElement;
    const style = getComputedStyle(root);
    return {
      choice: root.getAttribute('data-theme'),
      stored: localStorage.getItem('skelepress-theme'),
      systemDark: matchMedia('(prefers-color-scheme: dark)').matches,
      tokens: tokens.map((token) => style.getPropertyValue('--' + token).trim()).join(' '),
      surfaces: ['.content', `${chapter} p code`, `${chapter} pre`].map((selector) => {
        const node = document.querySelector(selector);
        return node && getComputedStyle(node).backgroundColor;
      }),
    };
  }, { tokens: paletteTokens, chapter });
  const [, paper, , , , , codeBg] = expected.split(' ');
  check(`${name} ${stage}: theme choice and storage match the system/manual path`,
    actual.choice === choice && actual.stored === choice && actual.systemDark === systemDark, JSON.stringify(actual));
  check(`${name} ${stage}: all seven palette tokens and the paper/inline/pre backgrounds compute`,
    actual.tokens === expected &&
      actual.surfaces[0] === rgb(paper) && actual.surfaces.slice(1).every((color) => color === rgb(codeBg)),
    JSON.stringify(actual));
}

// The omitted/default metrics pin the original reader layout in both modes.
// Read actual content and table/code metrics, not the custom properties alone.
const initialMetrics = [896, 16, 26.4, 12.8, 7.2];
const variants = [
  ['omitted', artifact, initialMetrics],
  ['default', presetDefault, initialMetrics],
  ['technical-compact', presetCompact, [1024, 15, 22.5, 8, 4], [10.5, '4', 'tabular-nums']],
  ['reading-comfortable', presetComfortable, [688, 18, 32.4, 12.8, 7.2], [20.7, '8', 'normal']],
  ['field-guide', presetFieldGuide, initialMetrics],
];
const emulateScheme = (value) => page.emulateMediaFeatures([{ name: 'prefers-color-scheme', value }]);
await emulateScheme('light');
async function readPresetStyles() {
  return page.evaluate(() => {
    const main = getComputedStyle(document.querySelector('main'));
    const pre = getComputedStyle(document.querySelector('main pre'));
    return {
      mode: document.documentElement.getAttribute('data-theme'),
      desk: getComputedStyle(document.body).backgroundColor,
      metrics: [main.maxWidth, main.fontSize, main.lineHeight,
        pre.paddingTop, getComputedStyle(document.querySelector('main td')).paddingTop].map(parseFloat),
      typography: [parseFloat(getComputedStyle(document.querySelector('main p')).marginTop),
        pre.tabSize, getComputedStyle(document.querySelector('main table')).fontVariantNumeric],
    };
  });
}
async function clearThemeChoice() {
  await page.evaluate(() => {
    localStorage.removeItem('skelepress-theme');
    document.documentElement.removeAttribute('data-theme');
  });
}
for (const [name, path, expected, typography] of variants) {
  await page.goto(artifactUrl(path), { waitUntil: 'networkidle0' });
  await clearThemeChoice();
  const matches = (actual) => actual.metrics.every((value, i) => Math.abs(value - expected[i]) < 0.05) &&
    (!typography || actual.typography.every((value, i) =>
      i === 0 ? Math.abs(value - typography[i]) < 0.05 : value === typography[i]));
  const darkPalette = darkPalettes[name];
  const light = await readPresetStyles();
  check(`${name}: light palette and preset layout`,
    light.desk === 'rgb(243, 245, 248)' && matches(light), JSON.stringify(light));
  await checkControlContrast(name, 'light');
  if (darkPalette) {
    await checkPresetPalette(name, 'system light', lightPalette);
    await checkContentContrast(name, 'light');
  }

  await page.click('.theme-toggle');
  const dark = await readPresetStyles();
  // field-guide keeps its original warm dark palette and the default layout.
  const darkDesk = darkPalette ? rgb(darkPalette.split(' ')[2])
    : name === 'field-guide' ? 'rgb(34, 29, 22)' : 'rgb(16, 20, 24)';
  check(`${name}: dark palette and same preset layout`,
    dark.mode === 'dark' && dark.desk === darkDesk && matches(dark), JSON.stringify(dark));
  await checkControlContrast(name, 'dark');
  if (darkPalette) {
    await checkPresetPalette(name, 'manual dark', darkPalette, 'dark');
    await checkContentContrast(name, 'manual dark');
  }

  if (name === 'field-guide') {
    const tokens = await page.evaluate(() => {
      const s = getComputedStyle(document.documentElement);
      return { ink: s.getPropertyValue('--ink').trim(), accent: s.getPropertyValue('--accent').trim(),
        paper: s.getPropertyValue('--paper').trim() };
    });
    check('field-guide: the accepted dark token pair is live (ink, accent, paper)',
      tokens.ink === '#e6ded2' && tokens.accent === '#d4a45f' && tokens.paper === '#2a241c',
      JSON.stringify(tokens));
    // The accepted candidate's contrasts, pinned permanently: body ink on
    // paper ≥ 4.5 (AA), the accent on paper ≥ 3 (large text/UI) (#278).
    const channels = (color) => {
      if (color.startsWith('#')) {
        const hex = color.slice(1);
        return [0, 1, 2].map((i) => parseInt(hex.slice(i * 2, i * 2 + 2), 16));
      }
      return color.match(/\d+/g).slice(0, 3).map(Number);
    };
    const relLum = (color) => {
      const [r, g, b] = channels(color).map((c) => {
        const v = c / 255;
        return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4);
      });
      return 0.2126 * r + 0.7152 * g + 0.0722 * b;
    };
    const ratio = (a, b) => {
      const x = relLum(a), y = relLum(b);
      return (Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05);
    };
    const bodyInk = await page.evaluate(() =>
      getComputedStyle(document.querySelector('main p')).color);
    const bodyRatio = ratio(bodyInk, tokens.paper);
    check('field-guide: body ink over the dark paper keeps AA (≥4.5:1)',
      bodyRatio >= 4.5, bodyRatio.toFixed(2) + ':1');
    // Advisory R3-002 of the 3.11.0 review cycle: the accent carries link
    // text, so it must meet AA for normal text (≥4.5:1), and the code
    // surface contrast must hold against its own background, not tokens.
    const linkRatio = ratio(tokens.accent, tokens.paper);
    const realCode = await page.evaluate(() => ({
      code: getComputedStyle(document.querySelector('main pre code')).color,
      bg: getComputedStyle(document.querySelector('main pre')).backgroundColor,
    }));
    const codeSurfaceRatio = ratio(realCode.code, realCode.bg);
    check('field-guide: dark link text keeps AA (≥4.5:1 over paper)',
      linkRatio >= 4.5, linkRatio.toFixed(2) + ':1');
    check('field-guide: dark code text keeps AA over its own surface (≥4.5:1)',
      codeSurfaceRatio >= 4.5, codeSurfaceRatio.toFixed(2) + ':1');
    // The procedure/checklist layout must actually win the cascade in a
    // rendered page, not merely exist in the artifact (advisory R3-001 of
    // the 3.11.0 review cycle): measure what the preset's rules compute.
    const cascade = await page.evaluate(() => {
      const section = document.querySelector('#content > section.level1');
      const li = document.querySelector('main ol > li');
      const nested = document.querySelector('main ol ol, main ul ul, main ol li ul, main ul li ol');
      return {
        sectionPad: section ? parseFloat(getComputedStyle(section).paddingTop) : null,
        liMargin: li ? parseFloat(getComputedStyle(li).marginTop) : null,
        liWeight: li ? getComputedStyle(li).fontWeight : null,
        liMarker: li ? getComputedStyle(li, '::marker').fontWeight : null,
        nestedMargin: nested ? parseFloat(getComputedStyle(nested).marginTop) : null,
      };
    });
    check('field-guide: the chapter step gap wins the cascade in the browser',
      cascade.sectionPad !== null && cascade.sectionPad > 34, JSON.stringify(cascade));
    check('field-guide: the list spacing and bold step markers are live',
      cascade.liMargin > 5 && cascade.liMarker !== null &&
        (parseFloat(cascade.liMarker) >= 700 || cascade.liMarker === 'bold')
        && cascade.nestedMargin !== null, JSON.stringify(cascade));
  }

  await page.reload({ waitUntil: 'networkidle0' });
  const remembered = await readPresetStyles();
  check(`${name}: dark preference survives reload without changing the preset`,
    remembered.mode === 'dark' && remembered.desk === dark.desk && matches(remembered),
    JSON.stringify(remembered));
  if (darkPalette) await checkPresetPalette(name, 'reloaded dark', darkPalette, 'dark');
  if (name === 'reading-comfortable' || name === 'field-guide') await checkExplicitDarkPrint(name);

  // Change the system preference on the live page with no explicit choice.
  // Run after the dark persistence/print checks so clearing it cannot mask them.
  await clearThemeChoice();
  await emulateScheme('dark');
  if (darkPalette) {
    await checkPresetPalette(name, 'system dark', darkPalette, null, true);
    await checkContentContrast(name, 'system dark');
    const automatic = await readPresetStyles();
    check(`${name}: live system dark keeps the same preset layout`, matches(automatic), JSON.stringify(automatic));

    await page.click('.theme-toggle');
    await checkPresetPalette(name, 'manual light under dark system', lightPalette, 'light', true);
    await page.reload({ waitUntil: 'networkidle0' });
    await checkPresetPalette(name, 'reloaded light under dark system', lightPalette, 'light', true);
  } else if (name === 'field-guide') {
    const autoDark = await page.evaluate(() => {
      const s = getComputedStyle(document.documentElement);
      return { mode: document.documentElement.getAttribute('data-theme'),
        ink: s.getPropertyValue('--ink').trim(), paper: s.getPropertyValue('--paper').trim() };
    });
    check('field-guide: the media-query dark path computes the warm palette',
      autoDark.mode === null && autoDark.ink === '#e6ded2' && autoDark.paper === '#2a241c',
      JSON.stringify(autoDark));
  }
  await emulateScheme('light');
}
for (const [name, path] of [['technical-compact', presetCompact], ['reading-comfortable', presetComfortable]]) {
  await checkMobileWideContent(name, path, true);
  await checkMobileWideContent(name, path, false);
}
for (const [name, path, width, accent] of [
  ['one custom stylesheet', cssOne, '800px', '#c8dff8'],
  ['two custom stylesheets', cssTwo, '752px', '#e9c5a1'],
]) {
  await page.goto(artifactUrl(path), { waitUntil: 'networkidle0' });
  await clearThemeChoice();
  const custom = await page.evaluate(async () => {
    const style = getComputedStyle(document.querySelector('main'));
    const imageUrl = /^url\("(data:image\/svg\+xml;[^"]+)"\)$/.exec(style.backgroundImage)?.[1];
    const image = new Image();
    if (imageUrl) {
      image.src = imageUrl;
      await image.decode();
    }
    return { width: style.maxWidth, font: style.fontSize, imageWidth: image.naturalWidth, imageHeight: image.naturalHeight };
  });
  check(`${name}: declaration order overrides the selected preset`,
    custom.width === width && custom.font === '15px', JSON.stringify(custom));
  check(`${name}: the relative background still decodes after moving its source`,
    custom.imageWidth === 17 && custom.imageHeight === 13, JSON.stringify(custom));
  await page.click('.theme-toggle');
  const linkColor = await page.$eval(contentLink, (link) => getComputedStyle(link).color);
  check(`${name}: ordered stylesheets override the preset's dark link color`,
    linkColor === rgb(accent), linkColor);
}
if (url.startsWith('file:')) {
  check('no remote resource requests from any preset', networkRequests.length === 0, networkRequests.join('; '));
}
check('zero page errors across the whole run', pageErrors.length === 0, pageErrors.join('; ').slice(0, 200));

await browser.close();
const failed = results.filter((r) => !r.ok).length;
console.log(JSON.stringify({ summary: { passed: results.length - failed, failed } }));
process.exit(failed === 0 ? 0 : 1);
