import { spawn, type ChildProcess } from 'node:child_process';
import fs from 'node:fs';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import puppeteer, { type Browser, type Page } from 'puppeteer-core';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..', '..');

const DEMO_BIRDS = [
  ['Northern Cardinal', 'Cardinalis cardinalis'],
  ['Black-capped Chickadee', 'Poecile atricapillus'],
  ['American Robin', 'Turdus migratorius'],
  ['Blue Jay', 'Cyanocitta cristata'],
  ['Dark-eyed Junco', 'Junco hyemalis'],
  ['Eastern Bluebird', 'Sialia sialis'],
  ['Carolina Wren', 'Thryothorus ludovicianus'],
  ['American Goldfinch', 'Spinus tristis'],
  ['Red-bellied Woodpecker', 'Melanerpes carolinus'],
  ['Tufted Titmouse', 'Baeolophus bicolor']
] as const;

function slugify(input: string): string {
  return input
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
}

function detectSystemChromium(): string {
  const candidates = [
    process.env.CHROME_BIN,
    '/usr/local/bin/chrome',
    '/usr/local/bin/chromium',
    '/usr/bin/google-chrome',
    '/usr/bin/google-chrome-stable',
    '/usr/bin/chromium',
    '/usr/bin/chromium-browser',
    '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
  ];
  for (const cand of candidates) {
    if (cand && fs.existsSync(cand)) {
      return cand;
    }
  }
  throw new Error('No Chromium or Google Chrome executable found (set CHROME_BIN)');
}

function seedOfflineArtworkCache(dataDir: string): void {
  const paperDir = path.join(dataDir, 'cache', 'paperbirb');
  fs.mkdirSync(path.join(paperDir, 'props'), { recursive: true });
  const svg =
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512">' +
    '<circle cx="256" cy="256" r="160" fill="#c1121f"/>' +
    '<circle cx="220" cy="220" r="16" fill="#1d3557"/></svg>';
  for (const [common, sci] of DEMO_BIRDS) {
    fs.writeFileSync(path.join(paperDir, `${slugify(`${common}-${sci}`)}.svg`), svg);
    fs.writeFileSync(path.join(paperDir, `${slugify(common)}.svg`), svg);
  }
}

function getFreePort(): Promise<number> {
  return new Promise((resolve, reject) => {
    const srv = net.createServer();
    srv.listen(0, '127.0.0.1', () => {
      const addr = srv.address();
      if (!addr || typeof addr === 'string') {
        srv.close();
        reject(new Error('failed to allocate port'));
        return;
      }
      const port = addr.port;
      srv.close(() => resolve(port));
    });
    srv.on('error', reject);
  });
}

async function waitForHealth(url: string, timeoutMs = 15_000): Promise<void> {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const res = await fetch(`${url}/healthz`);
      if (res.ok) return;
    } catch {
      // retry until ready
    }
    await new Promise((r) => setTimeout(r, 150));
  }
  throw new Error(`perchframed did not become healthy at ${url}`);
}

async function clickButtonByText(page: Page, selector: string, pattern: RegExp): Promise<void> {
  await page.waitForFunction(
    (sel, src, flags) => {
      const re = new RegExp(src, flags);
      const els = Array.from(document.querySelectorAll<HTMLButtonElement>(sel));
      return els.some((el) => !el.disabled && re.test(el.textContent || ''));
    },
    { timeout: 10_000 },
    selector,
    pattern.source,
    pattern.flags
  );
  const clicked = await page.evaluate(
    (sel, src, flags) => {
      const re = new RegExp(src, flags);
      const els = Array.from(document.querySelectorAll<HTMLButtonElement>(sel));
      const match = els.find((el) => !el.disabled && re.test(el.textContent || ''));
      if (!match) return false;
      match.click();
      return true;
    },
    selector,
    pattern.source,
    pattern.flags
  );
  expect(clicked).toBe(true);
}

describe('PerchFrame live Chromium E2E', () => {
  let serverProc: ChildProcess | null = null;
  let browser: Browser | null = null;
  let dataDir = '';
  let baseURL = '';

  beforeAll(async () => {
    const binPath = process.env.PERCHFRAMED_BIN;
    if (!binPath || !fs.existsSync(binPath)) {
      throw new Error(
        `PERCHFRAMED_BIN must point to a built perchframed binary (got ${JSON.stringify(binPath)})`
      );
    }
    dataDir = fs.mkdtempSync(path.join(os.tmpdir(), 'perchframe-e2e-'));
    seedOfflineArtworkCache(dataDir);
    const port = await getFreePort();
    baseURL = `http://127.0.0.1:${port}`;

    serverProc = spawn(
      binPath,
      ['-listen', `127.0.0.1:${port}`, '-data-dir', dataDir, '-title', 'E2E Yard', '-mdns=false'],
      {
        cwd: repoRoot,
        env: { ...process.env, PERCHFRAME_BIRDNET_URL: '', PERCHFRAME_ADMIN_PIN: '' },
        stdio: 'ignore'
      }
    );
    await waitForHealth(baseURL);

    const profileDir = path.join(dataDir, 'chrome-profile');
    fs.mkdirSync(profileDir, { recursive: true });
    browser = await puppeteer.launch({
      executablePath: detectSystemChromium(),
      headless: true,
      userDataDir: profileDir,
      defaultViewport: { width: 1280, height: 800 },
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-gpu', '--disable-dev-shm-usage']
    });
  });

  afterAll(async () => {
    if (browser) {
      await browser.close().catch(() => {});
    }
    if (serverProc && !serverProc.killed) {
      serverProc.kill('SIGTERM');
      await new Promise<void>((resolve) => {
        const timer = setTimeout(() => {
          serverProc?.kill('SIGKILL');
          resolve();
        }, 3_000);
        serverProc?.once('exit', () => {
          clearTimeout(timer);
          resolve();
        });
      });
    }
    if (dataDir) {
      fs.rmSync(dataDir, { recursive: true, force: true });
    }
  });

  it('completes 4-step Setup Wizard, renders all 5 views, enforces Admin PIN, and loads WebUSB flasher', async () => {
    const page = await browser!.newPage();
    const pageErrors: string[] = [];
    page.on('pageerror', (err) => pageErrors.push(err.message));

    await page.goto(baseURL, { waitUntil: 'domcontentloaded' });

    // Step 1: Pick Demo Yard -> Next
    await clickButtonByText(page, 'button.source-card', /Demo/i);
    await clickButtonByText(page, '.wiz-ftr button', /Next/i);

    // Step 2: Pick Museum Paper theme -> Next
    await clickButtonByText(page, 'button.wiz-theme-chip', /Museum Paper/i);
    await clickButtonByText(page, '.wiz-ftr button', /Next/i);

    // Step 3: Audio & quiet hours -> Next
    await page.waitForFunction(
      () => document.body.textContent?.includes('Quiet Hours') || document.body.textContent?.includes('Has Audio'),
      { timeout: 5_000 }
    );
    await clickButtonByText(page, '.wiz-ftr button', /Next/i);

    // Step 4: Set Optional Admin Passcode 2468 -> Start Watching
    const pinSelector = 'input[aria-label="Optional Admin Passcode"]';
    await page.waitForSelector(pinSelector, { visible: true, timeout: 5_000 });
    await page.type(pinSelector, '2468');
    await clickButtonByText(page, '.wiz-ftr button', /Start Watching/i);

    // Setup wizard closes and Gallery renders Demo Yard birds
    await page.waitForFunction(() => !document.querySelector('.overlay'), { timeout: 10_000 });
    const demoBirdNames = DEMO_BIRDS.map(([name]) => name);
    await page.waitForFunction(
      (names) => names.some((n) => (document.body.textContent || '').includes(n)),
      { timeout: 10_000 },
      demoBirdNames
    );

    // Shadowbox view
    await clickButtonByText(page, 'nav[aria-label="Primary views"] button', /^Shadowbox$/);
    expect(new URL(page.url()).pathname).toBe('/shadowbox');
    await page.waitForSelector('svg', { timeout: 10_000 });

    // Field Journal view
    await clickButtonByText(page, 'nav[aria-label="Primary views"] button', /^Journal$/);
    expect(new URL(page.url()).pathname).toBe('/journal');
    await page.waitForFunction(
      () => (document.body.textContent || '').includes('Northern Cardinal'),
      { timeout: 10_000 }
    );

    // Species grid view -> open SpeciesModal -> verify ✓ works immediately when session is unlocked (no stale PIN prompt)
    await clickButtonByText(page, 'nav[aria-label="Primary views"] button', /^Species$/);
    expect(new URL(page.url()).pathname).toBe('/species');
    await page.waitForFunction(
      () => (document.body.textContent || '').includes('Black-capped Chickadee'),
      { timeout: 10_000 }
    );
    await page.evaluate(() => {
      const cards = Array.from(document.querySelectorAll<HTMLElement>('button, [role="button"], .sp-card'));
      const card = cards.find((el) => (el.textContent || '').includes('Northern Cardinal'));
      card?.click();
    });
    await page.waitForSelector('[aria-labelledby="species-modal-title"]', { timeout: 5_000 });
    expect(await page.$('#pinField')).toBeNull();
    await page.click('button[title="Confirm detection"]');
    await page.waitForFunction(
      () =>
        (document.querySelector('.feedback')?.textContent || '').includes('Confirmed') &&
        !document.querySelector<HTMLButtonElement>('button[title="Confirm detection"]')?.disabled,
      { timeout: 5_000 }
    );
    await page.click('button[aria-label="Close"]');
    await page.waitForFunction(() => !document.querySelector('[aria-labelledby="species-modal-title"]'), {
      timeout: 5_000
    });

    // Yard dashboard view
    await clickButtonByText(page, 'nav[aria-label="Primary views"] button', /^Yard$/);
    expect(new URL(page.url()).pathname).toBe('/yard');
    await page.waitForFunction(
      () => (document.body.textContent || '').includes('Frames'),
      { timeout: 10_000 }
    );

    // Lock session -> verify SpeciesModal reveals & focuses inline Passcode input and Enter submits pending action
    await page.evaluate(async () => {
      await fetch('/api/auth/lock', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: '{}'
      });
    });
    await page.goto(`${baseURL}/species`, { waitUntil: 'domcontentloaded' });
    await page.waitForFunction(
      () => (document.body.textContent || '').includes('Northern Cardinal'),
      { timeout: 10_000 }
    );
    await page.evaluate(() => {
      const cards = Array.from(document.querySelectorAll<HTMLElement>('button, [role="button"], .sp-card'));
      const card = cards.find((el) => (el.textContent || '').includes('Northern Cardinal'));
      card?.click();
    });
    await page.waitForSelector('[aria-labelledby="species-modal-title"]', { timeout: 5_000 });
    // Passive passcode box stays hidden while browsing/listening; tapping ✓ opens the unlock form
    expect(await page.$('#pinField')).toBeNull();
    await page.waitForSelector('.unlock-pill', { visible: true, timeout: 5_000 });
    await page.click('button[title="Confirm detection"]');
    await page.waitForSelector('#pinField', { visible: true, timeout: 5_000 });
    await page.type('#pinField', '2468');
    await page.keyboard.press('Enter');
    await page.waitForFunction(
      () =>
        !document.querySelector('#pinField') &&
        (document.querySelector('.feedback')?.textContent || '').includes('Unlocked') &&
        (document.querySelector('.feedback')?.textContent || '').includes('Confirmed') &&
        !document.querySelector<HTMLButtonElement>('button[title="Confirm detection"]')?.disabled,
      { timeout: 5_000 }
    );
    await page.click('button[aria-label="Close"]');

    // Lock again and verify API auth enforcement directly
    const authStatuses = await page.evaluate(async () => {
      const lock = await fetch('/api/auth/lock', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: '{}'
      });
      const blockedWrite = await fetch('/api/cache/refresh', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: '{"pack":"paperbirb"}'
      });
      const badUnlock = await fetch('/api/auth/unlock', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: '{"pin":"0000"}'
      });
      const goodUnlock = await fetch('/api/auth/unlock', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: '{"pin":"2468"}'
      });
      return {
        lock: lock.status,
        blockedWrite: blockedWrite.status,
        badUnlock: badUnlock.status,
        goodUnlock: goodUnlock.status
      };
    });
    expect(authStatuses).toEqual({
      lock: 200,
      blockedWrite: 401,
      badUnlock: 401,
      goodUnlock: 200
    });

    // WebUSB flasher page renders cleanly with Restore Stock Frame option
    const flashRes = await page.goto(`${baseURL}/flash/`, { waitUntil: 'domcontentloaded' });
    expect(flashRes?.status()).toBe(200);
    const bodyText = await page.evaluate(() => document.body.textContent || '');
    expect(bodyText).toMatch(/PerchFrame/i);
    expect(bodyText).toMatch(/Restore Stock Frame/i);

    expect(pageErrors).toEqual([]);
    await page.close();
  });
});
