<script lang="ts">
  // Guided 3-step setup wizard: Bird Source -> Look & Art -> Ready.
  // Per-frame hardware controls (sound, night sleep, WallPanel) live in Yard -> Frames.
  import { untrack } from 'svelte';
  import { probeBirdNET, setAdminPIN } from '../api';
  import type { MediaStyle, ThemeMode, UISettings, WeatherInfo } from '../types';
  import { FRAME_THEMES } from '../yardTheme';

  interface Props {
    open: boolean;
    settings: UISettings;
    weather?: WeatherInfo;
    hasPin?: boolean;
    envManagedPin?: boolean;
    envManagedBirdNET?: boolean;
    envManagedGo2RTC?: boolean;
    onPreviewTheme?: (theme: ThemeMode | null) => void;
    onSave: (next: UISettings) => Promise<void>;
    onClose: () => void;
  }

  let {
    open,
    settings,
    hasPin = false,
    envManagedPin = false,
    envManagedBirdNET = false,
    onPreviewTheme,
    onSave,
    onClose
  }: Props = $props();

  type SourceKind = 'birdnet-go' | 'birdnet-pi' | 'birdweather' | 'demo';

  const STEPS = ['Bird Source', 'Look & Art', 'Ready'];

  const ART_PACKS: { id: MediaStyle; name: string; desc: string }[] = [
    { id: 'paperbirb', name: 'PaperBIRB', desc: 'Cut-paper birds & Shadowbox scenes' },
    { id: 'classic', name: 'Classic Cuts', desc: 'Vintage 1800s ornithological cutouts' },
    { id: 'illustrated', name: 'Inky Plates', desc: 'Hand-illustrated field-guide plates' },
    { id: 'photo', name: 'Wildlife Photos', desc: 'Real photography from iNaturalist' }
  ];

  function artPreviewUrl(st: MediaStyle): string {
    const q = new URLSearchParams({
      name: 'Northern Cardinal',
      sci: 'Cardinalis cardinalis',
      style: st,
      order: st,
      w: '280'
    });
    return `/api/photo/northern-cardinal.jpg?${q.toString()}`;
  }

  let step = $state(0);
  let sourceKind = $state<SourceKind>('birdnet-go');
  let birdnetUrl = $state('');
  let title = $state('');
  let theme = $state<ThemeMode>('dark');
  let selectedPacks = $state<MediaStyle[]>(['paperbirb', 'classic', 'illustrated', 'photo']);
  let pinInput = $state('');
  let removePinRequested = $state(false);
  let pinDrawerOpen = $state(false);

  let pinTooShort = $derived(pinInput.trim().length > 0 && pinInput.trim().length < 4);

  let probing = $state(false);
  let probeResult = $state<{ ok: boolean; msg: string } | null>(null);
  let saving = $state(false);
  let saveError = $state('');
  let copied = $state(false);
  let confirmDemoSwitch = $state(false);
  let savedGoInput = $state('http://127.0.0.1:8080');
  let savedPiInput = $state('birdnetpi.local');
  let savedBwInput = $state('');
  let wasOpen = false;

  function detectSourceKind(url: string): SourceKind {
    const lower = url.trim().toLowerCase();
    if (lower === 'birdweather://demo') return 'demo';
    if (lower.startsWith('birdweather://')) return 'birdweather';
    if (lower.startsWith('birdnetpi://') || lower.startsWith('birdnetpi+https://')) return 'birdnet-pi';
    return 'birdnet-go';
  }

  function normalizeSourceInput(kind: SourceKind, raw: string): string {
    const trimmed = raw.trim();
    if (kind === 'demo') return 'birdweather://demo';
    if (kind === 'birdweather') {
      if (!trimmed) return '';
      if (trimmed.toLowerCase().startsWith('birdweather://')) return trimmed;
      const idMatch = trimmed.match(/(\d+)\s*$/);
      return `birdweather://${idMatch ? idMatch[1] : trimmed.replace(/^\/+/, '')}`;
    }
    if (kind === 'birdnet-pi') {
      if (!trimmed) return 'birdnetpi://birdnetpi.local';
      const low = trimmed.toLowerCase();
      if (low.startsWith('birdnetpi://') || low.startsWith('birdnetpi+https://')) return trimmed;
      if (low.startsWith('https://')) return `birdnetpi+https://${trimmed.slice(8)}`;
      if (low.startsWith('http://')) return `birdnetpi://${trimmed.slice(7)}`;
      return `birdnetpi://${trimmed}`;
    }
    if (!trimmed) return 'http://127.0.0.1:8080';
    if (!/^https?:\/\//i.test(trimmed)) return `http://${trimmed}`;
    return trimmed;
  }

  function displayInputForSource(kind: SourceKind, url: string): string {
    const trimmed = url.trim();
    if (kind === 'birdweather' && trimmed.toLowerCase().startsWith('birdweather://')) {
      const rest = trimmed.slice('birdweather://'.length);
      return rest.toLowerCase() === 'demo' ? '' : rest;
    }
    if (kind === 'birdnet-pi' && trimmed.toLowerCase().startsWith('birdnetpi://')) {
      return trimmed.slice('birdnetpi://'.length);
    }
    return trimmed;
  }

  $effect(() => {
    const nowOpen = open;
    if (nowOpen && !wasOpen) {
      untrack(() => {
        step = envManagedBirdNET && !settings.setup_completed ? 1 : 0;
        const rawUrl = settings.birdnet_url || 'http://127.0.0.1:8080';
        sourceKind = detectSourceKind(rawUrl);
        birdnetUrl = displayInputForSource(sourceKind, rawUrl);
        savedGoInput = sourceKind === 'birdnet-go' ? birdnetUrl : 'http://127.0.0.1:8080';
        savedPiInput = sourceKind === 'birdnet-pi' ? birdnetUrl : 'birdnetpi.local';
        savedBwInput = sourceKind === 'birdweather' ? birdnetUrl : '';
        confirmDemoSwitch = false;
        title = settings.title || 'Backyard Birds';
        theme = settings.theme || 'dark';
        onPreviewTheme?.(theme);
        const allIds = ART_PACKS.map((p) => p.id);
        const existingPacks = (settings.enabled_media ?? []).filter((m): m is MediaStyle =>
          allIds.includes(m as MediaStyle)
        );
        if (existingPacks.length > 0) {
          if (!settings.setup_completed && (settings.default_media_mode ?? 'random') !== 'random' && settings.media_style) {
            selectedPacks = [settings.media_style];
          } else {
            selectedPacks = [...existingPacks];
          }
        } else {
          selectedPacks = [...allIds];
        }
        pinInput = '';
        removePinRequested = false;
        pinDrawerOpen = Boolean(hasPin || envManagedPin);
        probeResult = null;
        allowUnverifiedNext = false;
        saveError = '';
        copied = false;
        if (settings.setup_completed && !envManagedBirdNET) {
          void runProbe();
        }
        if (typeof Image !== 'undefined') {
          for (const pack of ART_PACKS) {
            const img = new Image();
            img.src = artPreviewUrl(pack.id);
          }
        }
      });
    }
    wasOpen = nowOpen;
  });

  function pickSourceKind(kind: SourceKind) {
    if (sourceKind === 'birdnet-go' && birdnetUrl.trim()) savedGoInput = birdnetUrl;
    else if (sourceKind === 'birdnet-pi' && birdnetUrl.trim()) savedPiInput = birdnetUrl;
    else if (sourceKind === 'birdweather' && birdnetUrl.trim()) savedBwInput = birdnetUrl;

    sourceKind = kind;
    confirmDemoSwitch = false;
    allowUnverifiedNext = false;
    saveError = '';
    probeResult = null;
    if (kind === 'demo') {
      probeResult = {
        ok: true,
        msg: 'Built-in sample backyard birds & weather (no microphone required).'
      };
    } else if (kind === 'birdweather') {
      birdnetUrl = savedBwInput;
    } else if (kind === 'birdnet-pi') {
      birdnetUrl = savedPiInput || 'birdnetpi.local';
    } else {
      birdnetUrl = savedGoInput || 'http://127.0.0.1:8080';
    }
  }

  async function runProbe(): Promise<boolean> {
    probing = true;
    probeResult = null;
    try {
      const normalized = normalizeSourceInput(sourceKind, birdnetUrl);
      const res = await probeBirdNET(normalized);
      if (res.ok) {
        const loc = res.latitude || res.longitude ? ' · weather auto-configured' : '';
        probeResult = { ok: true, msg: `Connected! ${res.species_count ?? 0} species found${loc}.` };
        return true;
      }
      const isLocalhost = /^https?:\/\/(127\.0\.0\.1|localhost)(:\d+)?(\/|$)/i.test(normalized);
      const hint = isLocalhost
        ? ' — try your server LAN IP (e.g. http://192.168.1.50:8080) or pick Demo Yard above.'
        : '';
      probeResult = { ok: false, msg: `${res.error || 'Could not reach bird source'}${hint}` };
      return false;
    } catch {
      probeResult = { ok: false, msg: 'Connection test failed.' };
      return false;
    } finally {
      probing = false;
    }
  }

  function toggleArtPack(id: MediaStyle) {
    if (selectedPacks.includes(id)) {
      if (selectedPacks.length <= 1) return;
      selectedPacks = selectedPacks.filter((p) => p !== id);
    } else {
      selectedPacks = [...selectedPacks, id];
    }
  }

  function selectAllArtPacks() {
    selectedPacks = ART_PACKS.map((p) => p.id);
  }

  let replacingLiveWithDemo = $derived(
    Boolean(
      settings.setup_completed &&
        !envManagedBirdNET &&
        sourceKind === 'demo' &&
        (settings.birdnet_url || '').trim().toLowerCase() !== 'birdweather://demo'
    )
  );

  async function finish() {
    if (replacingLiveWithDemo && !confirmDemoSwitch) {
      confirmDemoSwitch = true;
      step = 0;
      return;
    }
    const trimmedPin = pinInput.trim();
    if (!envManagedPin && trimmedPin.length > 0 && trimmedPin.length < 4) {
      saveError = 'Passcode must be at least 4 digits (or leave blank to keep LAN-open).';
      return;
    }
    saving = true;
    saveError = '';
    try {
      if (!envManagedPin) {
        if (trimmedPin.length >= 4) {
          await setAdminPIN(trimmedPin);
        } else if (removePinRequested && hasPin) {
          await setAdminPIN('');
        }
      }
      const normalizedUrl = envManagedBirdNET
        ? settings.birdnet_url
        : normalizeSourceInput(sourceKind, birdnetUrl) || settings.birdnet_url;
      const orderedMedia: MediaStyle[] =
        selectedPacks.length > 0 ? [...selectedPacks] : ART_PACKS.map((p) => p.id);
      const chosenStyle: MediaStyle = orderedMedia[0] ?? 'paperbirb';
      const nextMode =
        orderedMedia.length === 1
          ? 'priority'
          : settings.default_media_mode === 'rotate'
            ? 'rotate'
            : 'random';
      await onSave({
        ...settings,
        setup_completed: true,
        title: title.trim() || 'Backyard Birds',
        birdnet_url: normalizedUrl,
        theme,
        media_style: chosenStyle,
        enabled_media: orderedMedia,
        default_media_mode: nextMode
      });
      onClose();
    } catch (e) {
      saveError = e instanceof Error ? e.message : 'Failed to save settings';
    } finally {
      saving = false;
    }
  }

  let allowUnverifiedNext = $state(false);

  async function handleNextStep() {
    if (step === 0 && sourceKind !== 'demo' && !envManagedBirdNET) {
      if (!probeResult) {
        const ok = await runProbe();
        if (ok) {
          step = 1;
        } else {
          allowUnverifiedNext = true;
        }
        return;
      }
      if (!probeResult.ok && !allowUnverifiedNext) {
        allowUnverifiedNext = true;
        return;
      }
    }
    step += 1;
  }

  async function skipWizard() {
    if (!settings.setup_completed) {
      try {
        const curUrl = (settings.birdnet_url || '').trim();
        const hasVerifiedLive =
          envManagedBirdNET ||
          Boolean(probeResult?.ok) ||
          (curUrl !== '' && curUrl !== 'http://127.0.0.1:8080');
        await onSave({
          ...settings,
          setup_completed: true,
          birdnet_url: hasVerifiedLive ? settings.birdnet_url : 'birdweather://demo'
        });
      } catch {
        // Allow closing even if server is temporarily unreachable
      }
    }
    onClose();
  }

  let localFlasherUrl = $derived.by(() => {
    if (typeof window === 'undefined') return '/flash/';
    const { protocol, hostname, host } = window.location;
    if (protocol === 'https:' || hostname === 'localhost' || hostname.startsWith('127.') || hostname === '[::1]') {
      return '/flash/';
    }
    return `https://${host}/flash/`;
  });

  function artworkUrl(themeName: string): string {
    const t = encodeURIComponent(themeName || 'dark');
    if (typeof window !== 'undefined') {
      const m = window.location.pathname.match(/^(.*\/demo)(?:\/|$)/);
      if (m) return `${m[1]}/?view=artwork&theme=${t}`;
    }
    if (import.meta.env.BASE_URL === './') return `/?view=artwork&theme=${t}`;
    return `/artwork?theme=${t}`;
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
              {i + 1}. {s}
            </button>
          {/each}
        </div>
      </header>

      <div class="wiz-body">
        {#if step === 0}
          <p class="lead">Choose where PerchFrame gets your backyard bird sightings.</p>
          {#if envManagedBirdNET}
            <div class="probe-msg ok">✓ Bird source is pre-configured by your container environment (<code>{settings.birdnet_url}</code>).</div>
          {/if}

          <div class="source-grid">
            <button
              type="button"
              class="source-card"
              class:active={sourceKind === 'birdnet-go'}
              disabled={envManagedBirdNET}
              onclick={() => pickSourceKind('birdnet-go')}
            >
              <div class="sc-title">BirdNET-Go</div>
              <div class="sc-sub">Local mic or camera stream</div>
            </button>
            <button
              type="button"
              class="source-card"
              class:active={sourceKind === 'birdnet-pi'}
              disabled={envManagedBirdNET}
              onclick={() => pickSourceKind('birdnet-pi')}
            >
              <div class="sc-title">BirdNET-Pi</div>
              <div class="sc-sub">Raspberry Pi station</div>
            </button>
            <button
              type="button"
              class="source-card"
              class:active={sourceKind === 'birdweather'}
              disabled={envManagedBirdNET}
              onclick={() => pickSourceKind('birdweather')}
            >
              <div class="sc-title">BirdWeather</div>
              <div class="sc-sub">Your station or public ID</div>
            </button>
            <button
              type="button"
              class="source-card"
              class:active={sourceKind === 'demo'}
              disabled={envManagedBirdNET}
              onclick={() => pickSourceKind('demo')}
            >
              <div class="sc-title">Demo Yard</div>
              <div class="sc-sub">Sample birds, no hardware</div>
            </button>
          </div>

          {#if sourceKind !== 'demo'}
            <div class="field">
              <label for="bnUrl">
                {sourceKind === 'birdweather' ? 'BirdWeather Station ID' : sourceKind === 'birdnet-pi' ? 'BirdNET-Pi Hostname or IP' : 'BirdNET-Go Address'}
              </label>
              <div class="inline-row">
                <input
                  id="bnUrl"
                  type="text"
                  disabled={envManagedBirdNET}
                  bind:value={birdnetUrl}
                  placeholder={sourceKind === 'birdweather' ? 'e.g. 12345' : sourceKind === 'birdnet-pi' ? 'e.g. birdnetpi.local or 192.168.1.40' : 'http://127.0.0.1:8080'}
                />
                <button type="button" class="action-btn" disabled={probing} onclick={runProbe}>
                  {probing ? 'Testing...' : 'Test'}
                </button>
              </div>
              {#if probeResult}
                <div class="probe-msg" class:ok={probeResult.ok} class:err={!probeResult.ok}>
                  {probeResult.ok ? '✓' : '✕'} {probeResult.msg}
                  {#if !probeResult.ok && allowUnverifiedNext}
                    <div style="margin-top:4px;font-size:12px;opacity:0.9">
                      Station offline right now? Click <strong>Next →</strong> again to continue anyway, or pick <strong>Demo Yard</strong> above.
                    </div>
                  {/if}
                </div>
              {/if}
            </div>
          {:else if replacingLiveWithDemo}
            <div class="probe-msg err">
              {#if confirmDemoSwitch}
                <strong>Confirm switch to Demo Yard?</strong> This replaces your live station (<code>{settings.birdnet_url}</code>) with sample birds. Click <strong>Save</strong> again to confirm, or pick <strong>BirdNET-Go</strong> above to keep your live station.
              {:else}
                Your yard is currently connected to <code>{settings.birdnet_url}</code>. Saving <strong>Demo Yard</strong> will replace live sightings with sample birds.
              {/if}
            </div>
          {:else if probeResult}
            <div class="probe-msg" class:ok={probeResult.ok} class:err={!probeResult.ok}>
              {probeResult.ok ? '✓' : '✕'} {probeResult.msg}
            </div>
          {/if}
        {:else if step === 1}
          <p class="lead">Pick your yard title, theme, and the artwork styles you want to see.</p>
          <div class="field">
            <label for="yardTitle">Yard Title</label>
            <input id="yardTitle" type="text" bind:value={title} placeholder="Backyard Birds" />
          </div>
          <div class="field">
            <div class="lbl">Theme</div>
            <div class="wiz-theme-grid">
              {#each FRAME_THEMES as ft (ft.id)}
                <button
                  type="button"
                  class="wiz-theme-chip"
                  class:active={theme === ft.id}
                  onclick={() => {
                    theme = ft.id;
                    onPreviewTheme?.(ft.id);
                  }}
                >
                  <span class="wiz-swatches" aria-hidden="true">
                    <span style:background={ft.swatches[0]}></span>
                    <span style:background={ft.swatches[2]}></span>
                  </span>
                  <span>{ft.label}</span>
                </button>
              {/each}
            </div>
          </div>
          <div class="field">
            <div class="art-hdr-row">
              <div>
                <div class="lbl">Artwork Styles</div>
                <div class="sub">
                  {#if selectedPacks.length === 1}
                    Showing <strong>{ART_PACKS.find((p) => p.id === selectedPacks[0])?.name}</strong> — click more cards to mix styles.
                  {:else}
                    Mixing <strong>{selectedPacks.length} of {ART_PACKS.length}</strong> selected styles automatically.
                  {/if}
                </div>
              </div>
              <div class="art-hdr-actions">
                {#if selectedPacks.length < ART_PACKS.length}
                  <button type="button" class="art-sel-all" onclick={selectAllArtPacks}>Select All</button>
                {/if}
                <a
                  class="art-see-more"
                  href={artworkUrl(theme)}
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  See examples ↗
                </a>
              </div>
            </div>
            <div class="art-grid">
              {#each ART_PACKS as pack (pack.id)}
                {@const isChecked = selectedPacks.includes(pack.id)}
                <button
                  type="button"
                  role="checkbox"
                  aria-checked={isChecked}
                  class="art-card"
                  class:active={isChecked}
                  onclick={() => toggleArtPack(pack.id)}
                >
                  <span
                    class="wiz-art-thumb"
                    class:paper={pack.id === 'classic' || pack.id === 'illustrated'}
                    class:cover={pack.id === 'photo'}
                    aria-hidden="true"
                  >
                    <img src={artPreviewUrl(pack.id)} alt="" loading="eager" />
                    <span class="wiz-check" class:on={isChecked}>{isChecked ? '✓' : ''}</span>
                  </span>
                  <div class="art-copy">
                    <div class="sc-title">{pack.name}</div>
                    <div class="sc-sub">{pack.desc}</div>
                  </div>
                </button>
              {/each}
            </div>
          </div>
        {:else}
          <p class="lead">Your yard is ready. Open this address on any frame, tablet, or TV on your network:</p>
          <div class="inline-row">
            <div class="url-box">{typeof window !== 'undefined' ? window.location.origin : 'http://perchframe:8082'}</div>
            <button type="button" class="action-btn" onclick={copyFrameUrl}>{copied ? 'Copied ✓' : 'Copy'}</button>
          </div>

          <div class="quiet-links">
            <a class="ext-link" href={localFlasherUrl} target="_blank" rel="noopener noreferrer">
              Flash an Android Frame ↗
            </a>
            <span class="sep">·</span>
            <span class="sub">Pair E-Ink displays or tune per-frame sound &amp; night sleep anytime in <strong>Yard → Frames</strong>.</span>
          </div>

          <details class="pin-drawer" bind:open={pinDrawerOpen}>
            <summary>
              <span class="lbl-row">
                <span class="lbl">Admin Passcode</span>
                {#if envManagedPin}
                  <span class="sug-pill ok">Environment Managed</span>
                {:else if hasPin && !removePinRequested}
                  <span class="sug-pill ok">✓ Active</span>
                {:else}
                  <span class="sug-pill">Optional</span>
                {/if}
              </span>
            </summary>

            <div class="pin-drawer-body">
              <div class="row-between">
                <div class="sub">
                  {#if envManagedPin}
                    Managed via <code>PERCHFRAME_ADMIN_PIN</code> environment variable.
                  {:else}
                    Protects Yard settings and remote frame controls on shared Wi-Fi. Live bird views stay open.
                  {/if}
                </div>
                {#if !envManagedPin && hasPin && !removePinRequested}
                  <button
                    type="button"
                    class="action-btn sm"
                    onclick={() => {
                      removePinRequested = true;
                      pinInput = '';
                    }}
                  >
                    Remove Passcode
                  </button>
                {:else if !envManagedPin && removePinRequested}
                  <button
                    type="button"
                    class="action-btn sm"
                    onclick={() => {
                      removePinRequested = false;
                    }}
                  >
                    Keep Existing
                  </button>
                {/if}
              </div>

              {#if !envManagedPin}
                <input
                  type="password"
                  inputmode="numeric"
                  pattern="[0-9]*"
                  maxlength="12"
                  autocomplete="new-password"
                  aria-label="Optional Admin Passcode"
                  value={pinInput}
                  oninput={(e) => {
                    pinInput = e.currentTarget.value.replace(/\D+/g, '');
                    if (pinInput.length > 0) removePinRequested = false;
                  }}
                  placeholder={
                    removePinRequested
                      ? 'Passcode will be removed on Save (or enter 4+ digits for a new one)'
                      : hasPin
                        ? 'Enter new 4+ digit passcode to change, or leave blank to keep'
                        : 'Optional 4+ digit passcode (leave blank to keep LAN-open)'
                  }
                />
                {#if pinTooShort}
                  <div class="pin-hint">Enter at least 4 digits, or clear the field to keep LAN-open.</div>
                {/if}
              {/if}
            </div>
          </details>

          {#if saveError}
            <div class="probe-msg err">✕ {saveError}</div>
          {/if}
        {/if}
      </div>

      <footer class="wiz-ftr">
        <button type="button" class="action-btn ghost" onclick={skipWizard}>
          {settings.setup_completed ? 'Cancel' : 'Skip'}
        </button>
        <div class="inline-row">
          {#if step > 0}
            <button type="button" class="action-btn" onclick={() => (step -= 1)}>← Back</button>
          {/if}
          {#if settings.setup_completed && step < STEPS.length - 1}
            <button type="button" class="action-btn" disabled={saving} onclick={finish}>
              {saving ? 'Saving...' : replacingLiveWithDemo && confirmDemoSwitch ? 'Confirm Demo Yard' : 'Save'}
            </button>
          {/if}
          {#if step < STEPS.length - 1}
            <button type="button" class="action-btn primary" disabled={probing} onclick={handleNextStep}>
              {probing && step === 0 ? 'Testing...' : 'Next →'}
            </button>
          {:else}
            <button type="button" class="action-btn primary" disabled={saving || pinTooShort} onclick={finish}>
              {saving ? 'Saving...' : replacingLiveWithDemo && confirmDemoSwitch ? 'Confirm Demo Yard' : settings.setup_completed ? 'Save & Finish' : 'Start Watching →'}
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
    background: color-mix(in srgb, var(--bg) 78%, rgba(6, 9, 10, 0.35));
    backdrop-filter: blur(14px);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 16px;
    transition: background 0.2s ease;
  }

  .wizard {
    width: 100%;
    max-width: 780px;
    max-height: calc(100dvh - 24px);
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 24px;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    box-shadow: 0 30px 90px rgba(0, 0, 0, 0.45);
    transition: background 0.2s ease, border-color 0.2s ease, color 0.2s ease;
  }

  .wiz-hdr {
    padding: 18px 24px 14px;
    border-bottom: 1px solid var(--border);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 14px;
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
    font-size: 26px;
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
    padding: 6px 12px;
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
    color: var(--accent-ink);
    border-color: transparent;
  }

  .step-pill.done {
    color: var(--accent);
    border-color: var(--accent);
  }

  .wiz-body {
    padding: 20px 24px;
    display: flex;
    flex-direction: column;
    gap: 16px;
    min-height: 0;
    flex: 1;
    overflow-y: auto;
  }

  .wiz-theme-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px;
  }

  .wiz-theme-chip {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 10px 12px;
    border-radius: 12px;
    border: 1.5px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
  }

  .wiz-theme-chip.active {
    border-color: var(--accent);
    background: color-mix(in srgb, var(--accent) 14%, var(--surface-2));
  }

  .wiz-swatches {
    display: inline-flex;
    gap: 3px;
    flex-shrink: 0;
  }

  .wiz-swatches span {
    width: 13px;
    height: 13px;
    border-radius: 50%;
    border: 1px solid rgba(128, 128, 128, 0.35);
  }

  .lead {
    margin: 0;
    color: var(--muted);
    font-size: 15px;
    line-height: 1.5;
  }

  .source-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }

  .art-grid {
    margin-top: 6px;
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 10px;
  }

  .source-card {
    text-align: left;
    padding: 13px 15px;
    border-radius: 13px;
    border: 1.5px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    cursor: pointer;
    display: flex;
    flex-direction: column;
    gap: 3px;
    transition: border-color 0.15s ease, background 0.15s ease;
  }

  .art-card {
    text-align: left;
    padding: 0;
    border-radius: 14px;
    border: 2px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    cursor: pointer;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    transition: border-color 0.15s ease, transform 0.12s ease;
  }

  .source-card:hover:not(:disabled),
  .art-card:hover {
    border-color: color-mix(in srgb, var(--text) 28%, var(--border));
  }

  .art-card:hover {
    transform: translateY(-2px);
  }

  .source-card.active {
    border-color: var(--accent);
    background: color-mix(in srgb, var(--accent) 14%, var(--surface-2));
  }

  .art-card.active {
    border-color: var(--accent);
    box-shadow: 0 0 0 1px var(--accent);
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
    gap: 6px;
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

  input[type='text'],
  input[type='password'] {
    flex: 1;
    min-width: 0;
    padding: 10px 13px;
    border-radius: 11px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 14px;
    font-family: inherit;
  }

  .pin-drawer input[type='password'] {
    background: var(--surface);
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
    gap: 12px;
    flex-wrap: wrap;
  }

  .row-between > div:first-child {
    flex: 1;
    min-width: 200px;
  }

  .quiet-links {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    font-size: 13px;
  }

  .sep {
    color: var(--muted);
  }

  .ext-link {
    color: var(--accent);
    font-weight: 600;
    text-decoration: none;
  }

  .ext-link:hover {
    text-decoration: underline;
  }

  .probe-msg {
    font-size: 13px;
    font-weight: 600;
    padding: 10px 12px;
    border-radius: 10px;
  }

  .probe-msg.ok {
    background: color-mix(in srgb, var(--accent) 16%, var(--surface-2));
    color: var(--accent);
  }

  .probe-msg.err {
    background: rgba(248, 113, 113, 0.14);
    color: var(--danger);
  }

  .url-box {
    flex: 1;
    padding: 12px 15px;
    border-radius: 12px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 15px;
    color: var(--accent);
    word-break: break-all;
  }

  .pin-drawer {
    border-radius: 14px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    padding: 12px 15px;
  }

  .pin-drawer summary {
    cursor: pointer;
    list-style: none;
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .pin-drawer summary::after {
    content: '▸';
    color: var(--muted);
    font-size: 12px;
  }

  .pin-drawer[open] summary::after {
    content: '▾';
  }

  .pin-drawer-body {
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin-top: 12px;
    padding-top: 10px;
    border-top: 1px solid var(--border);
  }

  .lbl-row {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }

  .sug-pill {
    font-size: 11px;
    font-weight: 700;
    padding: 2px 9px;
    border-radius: 999px;
    background: color-mix(in srgb, var(--accent) 16%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--accent) 45%, var(--border));
    color: var(--accent);
  }

  .sug-pill.ok {
    background: color-mix(in srgb, var(--accent) 20%, var(--surface));
  }

  .pin-hint {
    font-size: 12px;
    font-weight: 600;
    color: var(--muted);
  }

  .art-hdr-row {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
  }

  .art-hdr-actions {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .art-sel-all,
  .art-see-more {
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--accent);
    border-radius: 999px;
    padding: 5px 11px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
    flex-shrink: 0;
    text-decoration: none;
    line-height: 1.3;
  }

  .art-sel-all:hover,
  .art-see-more:hover {
    border-color: var(--accent);
  }

  .art-copy {
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding: 9px 10px 10px;
  }

  .wiz-check {
    position: absolute;
    top: 7px;
    right: 7px;
    width: 22px;
    height: 22px;
    border-radius: 999px;
    border: 1.5px solid rgba(255, 255, 255, 0.55);
    background: rgba(11, 14, 13, 0.55);
    color: var(--accent-ink);
    font-size: 12px;
    font-weight: 800;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    transition: background 0.15s ease, border-color 0.15s ease;
  }

  .wiz-check.on {
    background: var(--accent);
    border-color: var(--accent);
  }

  .wiz-art-thumb {
    position: relative;
    width: 100%;
    aspect-ratio: 4 / 3;
    background: var(--surface);
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .wiz-art-thumb.paper {
    background: #f4eee1;
  }

  .wiz-art-thumb img {
    width: 100%;
    height: 100%;
    object-fit: contain;
    padding: 6px;
    box-sizing: border-box;
  }

  .wiz-art-thumb.cover img {
    object-fit: cover;
    padding: 0;
  }

  .wiz-ftr {
    padding: 14px 24px;
    border-top: 1px solid var(--border);
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .action-btn {
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    padding: 9px 16px;
    border-radius: 11px;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
  }

  .action-btn.sm {
    padding: 6px 12px;
    font-size: 12px;
  }

  .action-btn.ghost {
    background: transparent;
    border-color: transparent;
    color: var(--muted);
  }

  .action-btn.ghost:hover {
    color: var(--text);
    background: var(--surface-2);
  }

  .action-btn.primary {
    background: var(--accent);
    color: var(--accent-ink);
    border-color: transparent;
  }

  .action-btn:disabled {
    opacity: 0.5;
    cursor: default;
  }

  @media (max-width: 680px) {
    .source-grid,
    .art-grid,
    .wiz-theme-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }
</style>
