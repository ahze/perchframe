<script lang="ts">
  // Guided setup wizard: four short screens, clickable stepper when re-opening,
  // every write goes through /api/settings.
  import { untrack } from 'svelte';
  import { probeBirdNET } from '../api';
  import type { MediaStyle, NightMode, ThemeMode, UISettings } from '../types';

  interface Props {
    open: boolean;
    settings: UISettings;
    envManagedBirdNET?: boolean;
    envManagedGo2RTC?: boolean;
    onSave: (next: UISettings) => Promise<void>;
    onClose: () => void;
  }

  let { open, settings, envManagedBirdNET = false, onSave, onClose }: Props = $props();

  type SourceKind = 'birdnet-go' | 'birdnet-pi' | 'birdweather' | 'demo';

  const STEPS = ['Bird Source', 'Look & Art', 'Frame & Night', 'Ready'];
  const HOURS = Array.from({ length: 24 }, (_, h) => ({
    value: h,
    label: h === 0 ? '12 AM' : h < 12 ? `${h} AM` : h === 12 ? '12 PM' : `${h - 12} PM`
  }));

  const ART_PACKS: { id: MediaStyle; name: string; desc: string }[] = [
    { id: 'paperbirb', name: 'PaperBIRB', desc: 'Cut-paper birds with weather & seasonal props' },
    { id: 'classic', name: 'Classic Cuts', desc: '1,500+ vintage 1800s ornithological cutouts' },
    { id: 'illustrated', name: 'Inky Plates', desc: 'Hand-illustrated field-guide plates (205 species)' },
    { id: 'photo', name: 'HD Photos', desc: 'Wildlife photography from iNaturalist & Wikipedia' }
  ];

  let step = $state(0);
  let sourceKind = $state<SourceKind>('birdnet-go');
  let birdnetUrl = $state('');
  let title = $state('');
  let theme = $state<ThemeMode>('dark');
  let mediaStyle = $state<MediaStyle>('paperbirb');
  let nightMode = $state<NightMode>('sun');
  let nightStart = $state(21);
  let nightEnd = $state(6);
  let chime = $state(false);
  let wallpanelUrl = $state('');

  let probing = $state(false);
  let probeResult = $state<{ ok: boolean; msg: string } | null>(null);
  let saving = $state(false);
  let saveError = $state('');
  let copied = $state(false);
  let wasOpen = false;

  function detectSourceKind(url: string): SourceKind {
    const lower = url.trim().toLowerCase();
    if (lower === 'birdweather://demo') return 'demo';
    if (lower.startsWith('birdweather://')) return 'birdweather';
    if (lower.startsWith('birdnetpi://') || lower.startsWith('birdnetpi+https://')) return 'birdnet-pi';
    return 'birdnet-go';
  }

  $effect(() => {
    const nowOpen = open;
    if (nowOpen && !wasOpen) {
      untrack(() => {
        step = 0;
        birdnetUrl = settings.birdnet_url || 'http://127.0.0.1:8080';
        sourceKind = detectSourceKind(birdnetUrl);
        title = settings.title || 'Backyard Birds';
        theme = settings.theme || 'dark';
        mediaStyle = settings.media_style || 'paperbirb';
        nightStart = settings.night_start ?? 21;
        nightEnd = settings.night_end ?? 6;
        nightMode = settings.night_mode || (nightStart === nightEnd ? 'off' : 'sun');
        chime = Boolean(settings.chime);
        wallpanelUrl = settings.wallpanel_url || '';
        probeResult = null;
        saveError = '';
        copied = false;
      });
    }
    wasOpen = nowOpen;
  });

  function pickSourceKind(kind: SourceKind) {
    sourceKind = kind;
    probeResult = null;
    if (kind === 'demo') {
      birdnetUrl = 'birdweather://demo';
      void runProbe();
    } else if (kind === 'birdweather') {
      if (!birdnetUrl.toLowerCase().startsWith('birdweather://') || birdnetUrl.toLowerCase() === 'birdweather://demo') {
        birdnetUrl = 'birdweather://';
      }
    } else if (kind === 'birdnet-pi') {
      if (!birdnetUrl.toLowerCase().startsWith('birdnetpi://')) {
        birdnetUrl = 'birdnetpi://birdnetpi.local';
      }
    } else {
      if (
        birdnetUrl.toLowerCase().startsWith('birdweather://') ||
        birdnetUrl.toLowerCase().startsWith('birdnetpi://')
      ) {
        birdnetUrl = 'http://127.0.0.1:8080';
      }
    }
  }

  async function runProbe() {
    probing = true;
    probeResult = null;
    try {
      const res = await probeBirdNET(birdnetUrl.trim());
      if (res.ok) {
        const loc = res.latitude || res.longitude ? ' · weather auto-configured' : '';
        probeResult = { ok: true, msg: `Connected! ${res.species_count ?? 0} species found${loc}.` };
      } else {
        probeResult = { ok: false, msg: res.error || 'Could not reach bird source.' };
      }
    } catch {
      probeResult = { ok: false, msg: 'Connection test failed.' };
    } finally {
      probing = false;
    }
  }

  async function finish() {
    saving = true;
    saveError = '';
    try {
      await onSave({
        ...settings,
        setup_completed: true,
        title: title.trim() || 'Backyard Birds',
        birdnet_url: birdnetUrl.trim() || settings.birdnet_url,
        wallpanel_url: wallpanelUrl.trim(),
        theme,
        media_style: mediaStyle,
        night_mode: nightMode,
        night_start: nightMode === 'off' ? 0 : Number(nightStart),
        night_end: nightMode === 'off' ? 0 : Number(nightEnd),
        chime
      });
      onClose();
    } catch (e) {
      saveError = e instanceof Error ? e.message : 'Failed to save settings';
    } finally {
      saving = false;
    }
  }

  async function skipWizard() {
    if (!settings.setup_completed) {
      try {
        await onSave({ ...settings, setup_completed: true });
      } catch {
        // Allow closing even if server is temporarily unreachable
      }
    }
    onClose();
  }

  async function copyFrameUrl() {
    const url = typeof window !== 'undefined' ? window.location.origin : 'http://perchframe:8082';
    try {
      await navigator.clipboard?.writeText(url);
      copied = true;
      setTimeout(() => (copied = false), 2000);
    } catch {
      // Ignore clipboard restriction on non-HTTPS LAN
    }
  }
</script>

{#if open}
  <div class="overlay" role="presentation" onkeydown={(e) => e.key === 'Escape' && onClose()}>
    <div class="wizard" role="dialog" aria-modal="true" aria-label="PerchFrame Setup">
      <header class="wiz-hdr">
        <div>
          <div class="kicker">PerchFrame Setup</div>
          <h2>{STEPS[step]}</h2>
        </div>
        <div class="stepper">
          {#each STEPS as s, i}
            <button
              type="button"
              class="step-pill"
              class:active={i === step}
              class:done={i < step}
              onclick={() => (step = i)}
            >
              {i + 1} {s}
            </button>
          {/each}
        </div>
      </header>

      <div class="wiz-body">
        {#if step === 0}
          <p class="lead">Choose where PerchFrame gets your backyard bird detections.</p>

          <div class="source-grid">
            <button
              type="button"
              class="source-card"
              class:active={sourceKind === 'birdnet-go'}
              onclick={() => pickSourceKind('birdnet-go')}
            >
              <div class="sc-title">BirdNET-Go</div>
              <div class="sc-sub">Live SSE, audio &amp; verify</div>
            </button>
            <button
              type="button"
              class="source-card"
              class:active={sourceKind === 'birdnet-pi'}
              onclick={() => pickSourceKind('birdnet-pi')}
            >
              <div class="sc-title">BirdNET-Pi</div>
              <div class="sc-sub">Raspberry Pi station</div>
            </button>
            <button
              type="button"
              class="source-card"
              class:active={sourceKind === 'birdweather'}
              onclick={() => pickSourceKind('birdweather')}
            >
              <div class="sc-title">BirdWeather</div>
              <div class="sc-sub">Public PUC / station ID</div>
            </button>
            <button
              type="button"
              class="source-card"
              class:active={sourceKind === 'demo'}
              onclick={() => pickSourceKind('demo')}
            >
              <div class="sc-title">Demo Yard</div>
              <div class="sc-sub">Try with zero hardware</div>
            </button>
          </div>

          <div class="field">
            <label for="bnUrl">
              {sourceKind === 'birdweather' ? 'BirdWeather Station URL' : sourceKind === 'birdnet-pi' ? 'BirdNET-Pi URL' : 'Bird Source URL'}
            </label>
            <div class="inline-row">
              <input
                id="bnUrl"
                type="text"
                bind:value={birdnetUrl}
                placeholder={sourceKind === 'birdweather' ? 'birdweather://12345' : sourceKind === 'birdnet-pi' ? 'birdnetpi://birdnetpi.local' : 'http://127.0.0.1:8080'}
              />
              <button type="button" class="action-btn primary" disabled={probing} onclick={runProbe}>
                {probing ? 'Testing...' : 'Test Connection'}
              </button>
            </div>
            {#if probeResult}
              <div class="probe-msg" class:ok={probeResult.ok} class:err={!probeResult.ok}>
                {probeResult.ok ? '✓' : '✕'} {probeResult.msg}
              </div>
            {/if}
          </div>
        {:else if step === 1}
          <p class="lead">Choose how PerchFrame looks on your kitchen counter or wall.</p>
          <div class="field">
            <label for="yardTitle">Yard Title</label>
            <input id="yardTitle" type="text" bind:value={title} placeholder="Backyard Birds" />
          </div>
          <div class="row-between">
            <div>
              <div class="lbl">Theme</div>
              <div class="sub">Dark Gallery or Museum Paper</div>
            </div>
            <div class="seg">
              <button type="button" class:active={theme === 'dark'} onclick={() => (theme = 'dark')}>Dark</button>
              <button type="button" class:active={theme === 'paper'} onclick={() => (theme = 'paper')}>Paper</button>
            </div>
          </div>
          <div class="field">
            <div class="lbl">Starting Artwork Style</div>
            <div class="sub">You can mix, reorder, or auto-rotate all 4 packs per frame in Yard → Frames.</div>
            <div class="art-grid">
              {#each ART_PACKS as pack}
                <button
                  type="button"
                  class="art-card"
                  class:active={mediaStyle === pack.id}
                  onclick={() => (mediaStyle = pack.id)}
                >
                  <div class="sc-title">{pack.name}</div>
                  <div class="sc-sub">{pack.desc}</div>
                </button>
              {/each}
            </div>
          </div>
        {:else if step === 2}
          <p class="lead">Choose quiet hours and whether PerchFrame plays a gentle chime when a bird arrives.</p>
          <div class="row-between">
            <div>
              <div class="lbl">Night Schedule</div>
              <div class="sub">
                {#if nightMode === 'off'}
                  Disabled — stays awake all night
                {:else if nightMode === 'sun'}
                  Auto-dims at local sunset and wakes at sunrise using your BirdNET-Go location
                {:else}
                  Ultra-dim clock from {HOURS[nightStart]?.label ?? '9 PM'} to {HOURS[nightEnd]?.label ?? '6 AM'}, tap to wake
                {/if}
              </div>
            </div>
            <div class="inline-row">
              <div class="seg">
                <button type="button" class:active={nightMode === 'off'} onclick={() => (nightMode = 'off')}>Off</button>
                <button type="button" class:active={nightMode === 'sun'} onclick={() => (nightMode = 'sun')}>Sunset–Sunrise</button>
                <button
                  type="button"
                  class:active={nightMode === 'custom'}
                  onclick={() => {
                    nightMode = 'custom';
                    if (nightStart === nightEnd) {
                      nightStart = 21;
                      nightEnd = 6;
                    }
                  }}
                >
                  Custom
                </button>
              </div>
              {#if nightMode === 'custom'}
                <select class="hour-sel" aria-label="Night mode start hour" bind:value={nightStart}>
                  {#each HOURS as h}
                    <option value={h.value}>{h.label}</option>
                  {/each}
                </select>
                <span>to</span>
                <select class="hour-sel" aria-label="Night mode end hour" bind:value={nightEnd}>
                  {#each HOURS as h}
                    <option value={h.value}>{h.label}</option>
                  {/each}
                </select>
              {/if}
            </div>
          </div>
          <div class="row-between">
            <div>
              <div class="lbl">Arrival Chime</div>
              <div class="sub">Play a soft two-note chime when a new bird sings</div>
            </div>
            <div class="seg">
              <button type="button" class:active={!chime} onclick={() => (chime = false)}>Off</button>
              <button type="button" class:active={chime} onclick={() => (chime = true)}>On</button>
            </div>
          </div>
          <p class="sub">Using an Android frame with WallPanel or Fully Kiosk? You can enable physical backlight dimming per frame under <strong>Yard → Frames → Advanced</strong>.</p>
        {:else}
          <p class="lead">Everything is ready. Point WallPanel, Fully Kiosk, or any tablet browser at:</p>
          <div class="inline-row">
            <div class="url-box">{typeof window !== 'undefined' ? window.location.origin : 'http://perchframe:8082'}</div>
            <button type="button" class="action-btn" onclick={copyFrameUrl}>{copied ? 'Copied ✓' : 'Copy'}</button>
          </div>
          <p class="sub">You can pair more frames, configure Frigate or alerts, or re-run setup anytime under <strong>Yard</strong>.</p>
          {#if saveError}
            <div class="probe-msg err">✕ {saveError}</div>
          {/if}
        {/if}
      </div>

      <footer class="wiz-ftr">
        <button type="button" class="action-btn" onclick={skipWizard}>
          {settings.setup_completed ? 'Cancel' : 'Skip'}
        </button>
        <div class="inline-row">
          {#if step > 0}
            <button type="button" class="action-btn" onclick={() => (step -= 1)}>Back</button>
          {/if}
          {#if settings.setup_completed && step < STEPS.length - 1}
            <button type="button" class="action-btn" disabled={saving} onclick={finish}>
              {saving ? 'Saving...' : 'Save'}
            </button>
          {/if}
          {#if step < STEPS.length - 1}
            <button type="button" class="action-btn primary" onclick={() => (step += 1)}>Next →</button>
          {:else}
            <button type="button" class="action-btn primary" disabled={saving} onclick={finish}>
              {saving ? 'Saving...' : 'Save & Finish'}
            </button>
          {/if}
        </div>
      </footer>
    </div>
  </div>
{/if}

<style>
  .overlay {
    position: absolute;
    inset: 0;
    z-index: 90;
    background: rgba(6, 9, 10, 0.84);
    backdrop-filter: blur(14px);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 24px;
  }

  .wizard {
    width: 100%;
    max-width: 760px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 24px;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    box-shadow: 0 30px 90px rgba(0, 0, 0, 0.65);
  }

  .wiz-hdr {
    padding: 22px 26px 18px;
    border-bottom: 1px solid var(--border);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    flex-wrap: wrap;
  }

  .kicker {
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.14em;
    color: var(--accent);
    font-weight: 700;
  }

  .wiz-hdr h2 {
    margin: 4px 0 0;
    font-family: var(--font-serif);
    font-size: 28px;
    font-weight: 700;
  }

  .stepper {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }

  .step-pill {
    font-size: 12px;
    font-weight: 600;
    padding: 6px 11px;
    border-radius: 999px;
    border: 1px solid var(--border);
    color: var(--muted);
    background: var(--surface-2);
    cursor: pointer;
    font-family: inherit;
    transition: border-color 0.15s ease, color 0.15s ease;
  }

  .step-pill:hover {
    color: var(--text);
  }

  .step-pill.active {
    background: var(--accent);
    color: #08120c;
    border-color: transparent;
  }

  .step-pill.done {
    color: var(--accent);
    border-color: var(--accent);
  }

  .wiz-body {
    padding: 24px 26px;
    display: flex;
    flex-direction: column;
    gap: 18px;
    min-height: 290px;
  }

  .lead {
    margin: 0;
    color: var(--muted);
    font-size: 15px;
    line-height: 1.5;
  }

  .source-grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 10px;
  }

  .art-grid {
    margin-top: 4px;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }

  .source-card,
  .art-card {
    text-align: left;
    padding: 12px 14px;
    border-radius: 14px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    cursor: pointer;
    display: flex;
    flex-direction: column;
    gap: 4px;
    transition: border-color 0.15s ease, background 0.15s ease;
  }

  .source-card:hover:not(:disabled),
  .art-card:hover {
    border-color: var(--accent);
  }

  .source-card.active,
  .art-card.active {
    border-color: var(--accent);
    background: rgba(74, 222, 128, 0.12);
  }

  .source-card:disabled {
    opacity: 0.55;
    cursor: not-allowed;
  }

  .sc-title {
    font-size: 14px;
    font-weight: 700;
    color: var(--text);
  }

  .sc-sub {
    font-size: 12px;
    color: var(--muted);
    line-height: 1.35;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .field label,
  .lbl {
    font-size: 14px;
    font-weight: 600;
  }

  .sub {
    color: var(--muted);
    font-size: 13px;
    font-weight: 400;
  }

  input[type='text'] {
    flex: 1;
    min-width: 0;
    padding: 11px 14px;
    border-radius: 12px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 15px;
    font-family: inherit;
  }

  .inline-row {
    display: flex;
    gap: 10px;
    align-items: center;
    flex-wrap: wrap;
  }

  .row-between {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    flex-wrap: wrap;
  }

  .seg {
    display: inline-flex;
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 12px;
    padding: 3px;
    gap: 3px;
  }

  .seg button {
    border: 0;
    background: transparent;
    color: var(--muted);
    padding: 8px 14px;
    border-radius: 9px;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
  }

  .seg button.active {
    background: var(--accent);
    color: #08120c;
  }

  .hour-sel {
    padding: 8px 10px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
  }

  .probe-msg {
    font-size: 13px;
    font-weight: 600;
    padding: 10px 12px;
    border-radius: 10px;
  }

  .probe-msg.ok {
    background: rgba(74, 222, 128, 0.14);
    color: var(--accent);
  }

  .probe-msg.err {
    background: rgba(248, 113, 113, 0.14);
    color: var(--danger);
  }

  .url-box {
    flex: 1;
    padding: 14px 16px;
    border-radius: 14px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 16px;
    color: var(--accent);
    word-break: break-all;
  }

  .wiz-ftr {
    padding: 16px 26px;
    border-top: 1px solid var(--border);
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .action-btn {
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    padding: 10px 18px;
    border-radius: 12px;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
  }

  .action-btn.primary {
    background: var(--accent);
    color: #08120c;
    border-color: transparent;
  }

  .action-btn:disabled {
    opacity: 0.5;
    cursor: default;
  }

  @media (max-width: 640px) {
    .source-grid,
    .art-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }
</style>
