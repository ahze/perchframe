<script lang="ts">
  // Guided setup wizard: four short screens, clickable stepper when re-opening,
  // every write goes through /api/settings.
  import { untrack } from 'svelte';
  import { probeBirdNET, setAdminPIN } from '../api';
  import type { CritterMode, MediaStyle, NightMode, ThemeMode, UISettings, WeatherInfo } from '../types';
  import {
    effectiveDimKind,
    effectiveWakeKind,
    formatClockMinutes,
    resolveNightWindow
  } from '../night';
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
    weather,
    hasPin = false,
    envManagedPin = false,
    envManagedBirdNET = false,
    onPreviewTheme,
    onSave,
    onClose
  }: Props = $props();

  type SourceKind = 'birdnet-go' | 'birdnet-pi' | 'birdweather' | 'demo';

  const STEPS = ['Bird Source', 'Look & Art', 'Frame & Night', 'Ready'];
  const HOURS = Array.from({ length: 24 }, (_, h) => ({
    value: h,
    label: h === 0 ? '12 AM' : h < 12 ? `${h} AM` : h === 12 ? '12 PM' : `${h - 12} PM`
  }));

  const SUN_OFFSETS = [
    { value: -120, label: '−2h' },
    { value: -60, label: '−1h' },
    { value: -30, label: '−30m' },
    { value: 0, label: 'Exact' },
    { value: 30, label: '+30m' },
    { value: 60, label: '+1h' },
    { value: 120, label: '+2h' },
    { value: 180, label: '+3h' },
    { value: 240, label: '+4h' }
  ];

  const DIM_BOUND_OPTIONS: Array<{ value: string; label: string }> = [
    { value: '', label: 'No limit' },
    { value: '17:00', label: '5:00 PM' },
    { value: '18:00', label: '6:00 PM' },
    { value: '19:00', label: '7:00 PM' },
    { value: '19:30', label: '7:30 PM' },
    { value: '20:00', label: '8:00 PM' },
    { value: '20:30', label: '8:30 PM' },
    { value: '21:00', label: '9:00 PM' },
    { value: '21:30', label: '9:30 PM' },
    { value: '22:00', label: '10:00 PM' },
    { value: '22:30', label: '10:30 PM' },
    { value: '23:00', label: '11:00 PM' },
    { value: '23:30', label: '11:30 PM' },
    { value: '00:00', label: '12:00 AM' }
  ];

  const WAKE_BOUND_OPTIONS: Array<{ value: string; label: string }> = [
    { value: '', label: 'No limit' },
    { value: '05:00', label: '5:00 AM' },
    { value: '05:30', label: '5:30 AM' },
    { value: '06:00', label: '6:00 AM' },
    { value: '06:30', label: '6:30 AM' },
    { value: '07:00', label: '7:00 AM' },
    { value: '07:30', label: '7:30 AM' },
    { value: '08:00', label: '8:00 AM' },
    { value: '08:30', label: '8:30 AM' },
    { value: '09:00', label: '9:00 AM' },
    { value: '09:30', label: '9:30 AM' },
    { value: '10:00', label: '10:00 AM' },
    { value: '10:30', label: '10:30 AM' },
    { value: '11:00', label: '11:00 AM' },
    { value: '12:00', label: '12:00 PM' }
  ];

  const ART_PACKS: { id: MediaStyle; name: string; desc: string }[] = [
    { id: 'paperbirb', name: 'PaperBIRB', desc: 'Cut-paper birds with weather & seasonal props' },
    { id: 'classic', name: 'Classic Cuts', desc: '1,500+ vintage 1800s ornithological cutouts' },
    { id: 'illustrated', name: 'Inky Plates', desc: 'Hand-illustrated field-guide plates (205 species)' },
    { id: 'photo', name: 'HD Photos', desc: 'Wildlife photography from iNaturalist & Wikipedia' }
  ];

  function artPreviewUrl(st: MediaStyle): string {
    const q = new URLSearchParams({
      name: 'Northern Cardinal',
      sci: 'Cardinalis cardinalis',
      style: st,
      order: st,
      w: '240'
    });
    return `/api/photo/northern-cardinal.jpg?${q.toString()}`;
  }

  let step = $state(0);
  let sourceKind = $state<SourceKind>('birdnet-go');
  let birdnetUrl = $state('');
  let title = $state('');
  let theme = $state<ThemeMode>('dark');
  let selectedPacks = $state<MediaStyle[]>(['paperbirb', 'classic', 'illustrated', 'photo']);
  let nightMode = $state<NightMode>('off');
  let nightStart = $state(21);
  let nightEnd = $state(6);
  let sunsetOffsetMin = $state(0);
  let sunriseOffsetMin = $state(0);
  let nightDimKind = $state<'sun' | 'fixed'>('sun');
  let nightWakeKind = $state<'sun' | 'fixed'>('sun');
  let nightDimNotBefore = $state('');
  let nightDimNotAfter = $state('');
  let nightWakeNotBefore = $state('');
  let nightWakeNotAfter = $state('');
  let nightBoundsOpen = $state(false);
  let hasAudio = $state(true);
  let chime = $state(false);
  let critterMode = $state<CritterMode>('badge');
  let wallpanelUrl = $state('');
  let pinInput = $state('');
  let removePinRequested = $state(false);

  let pinTooShort = $derived(pinInput.trim().length > 0 && pinInput.trim().length < 4);

  let hasAnyNightBounds = $derived(
    Boolean(nightDimNotBefore || nightDimNotAfter || nightWakeNotBefore || nightWakeNotAfter)
  );
  let wizNightWindow = $derived(
    resolveNightWindow(
      {
        night_mode: nightMode,
        night_start: nightStart,
        night_end: nightEnd,
        sunset_offset_min: sunsetOffsetMin,
        sunrise_offset_min: sunriseOffsetMin,
        night_dim_kind: nightDimKind,
        night_wake_kind: nightWakeKind,
        night_dim_not_before: nightDimNotBefore,
        night_dim_not_after: nightDimNotAfter,
        night_wake_not_before: nightWakeNotBefore,
        night_wake_not_after: nightWakeNotAfter
      },
      weather
    )
  );

  function setWizNightEnabled(enabled: boolean) {
    if (!enabled) {
      nightMode = 'off';
      return;
    }
    if (nightStart === nightEnd) {
      nightStart = 21;
      nightEnd = 7;
    }
    nightMode = nightDimKind === 'sun' || nightWakeKind === 'sun' ? 'sun' : 'custom';
  }

  function setWizDimKind(kind: 'sun' | 'fixed') {
    nightDimKind = kind;
    if (nightStart === nightEnd) nightStart = 21;
    nightMode = kind === 'sun' || nightWakeKind === 'sun' ? 'sun' : 'custom';
  }

  function setWizWakeKind(kind: 'sun' | 'fixed') {
    nightWakeKind = kind;
    if (nightStart === nightEnd) nightEnd = 7;
    nightMode = nightDimKind === 'sun' || kind === 'sun' ? 'sun' : 'custom';
  }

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
        nightStart = settings.night_start ?? 21;
        nightEnd = settings.night_end ?? 6;
        nightMode = settings.night_mode || 'off';
        sunsetOffsetMin = settings.sunset_offset_min ?? 0;
        sunriseOffsetMin = settings.sunrise_offset_min ?? 0;
        nightDimKind =
          settings.night_dim_kind === 'sun' || settings.night_dim_kind === 'fixed'
            ? settings.night_dim_kind
            : nightMode === 'off'
              ? 'sun'
              : effectiveDimKind({
                  night_mode: nightMode,
                  night_start: nightStart,
                  night_end: nightEnd,
                  night_dim_kind: settings.night_dim_kind
                });
        nightWakeKind =
          settings.night_wake_kind === 'sun' || settings.night_wake_kind === 'fixed'
            ? settings.night_wake_kind
            : nightMode === 'off'
              ? 'sun'
              : effectiveWakeKind({
                  night_mode: nightMode,
                  night_start: nightStart,
                  night_end: nightEnd,
                  night_wake_kind: settings.night_wake_kind
                });
        nightDimNotBefore = settings.night_dim_not_before ?? '';
        nightDimNotAfter = settings.night_dim_not_after ?? '';
        nightWakeNotBefore = settings.night_wake_not_before ?? '';
        nightWakeNotAfter = settings.night_wake_not_after ?? '';
        nightBoundsOpen = Boolean(
          nightDimNotBefore || nightDimNotAfter || nightWakeNotBefore || nightWakeNotAfter
        );
        hasAudio = settings.has_audio !== false;
        chime = hasAudio ? Boolean(settings.chime) : false;
        critterMode = settings.critter_mode ?? 'badge';
        wallpanelUrl = settings.wallpanel_url || '';
        pinInput = '';
        removePinRequested = false;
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
      // Never overwrite savedGoInput / birdnetUrl when clicking Demo Yard to explore
      probeResult = {
        ok: true,
        msg: 'Built-in simulated backyard birds & weather (no hardware required).'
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
        ? " — if PerchFrame is running in Docker/Podman, enter your server's LAN IP (e.g. http://192.168.1.50:8080) or use --network host, or pick Demo Yard above."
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
      saveError = 'Passcode must be at least 4 characters (or leave blank to keep LAN-open).';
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
      const effNightMode: NightMode =
        nightMode === 'off'
          ? 'off'
          : nightDimKind === 'sun' || nightWakeKind === 'sun'
            ? 'sun'
            : 'custom';
      await onSave({
        ...settings,
        setup_completed: true,
        title: title.trim() || 'Backyard Birds',
        birdnet_url: normalizedUrl,
        wallpanel_url: '',
        theme,
        media_style: chosenStyle,
        enabled_media: orderedMedia,
        default_media_mode: nextMode,
        night_mode: effNightMode,
        night_start: Number(nightStart),
        night_end: Number(nightEnd),
        sunset_offset_min: Number(sunsetOffsetMin),
        sunrise_offset_min: Number(sunriseOffsetMin),
        night_dim_kind: nightDimKind,
        night_wake_kind: nightWakeKind,
        night_dim_not_before: nightDimNotBefore,
        night_dim_not_after: nightDimNotAfter,
        night_wake_not_before: nightWakeNotBefore,
        night_wake_not_after: nightWakeNotAfter,
        critter_mode: critterMode,
        has_audio: hasAudio,
        chime: hasAudio ? chime : false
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
              {i + 1} {s}
            </button>
          {/each}
        </div>
      </header>

      <div class="wiz-body">
        {#if step === 0}
          <p class="lead">Choose where PerchFrame gets your backyard bird detections.</p>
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
              <div class="sc-sub">Live stream, audio &amp; verify</div>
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
              <div class="sc-sub">Public PUC / station ID</div>
            </button>
            <button
              type="button"
              class="source-card"
              class:active={sourceKind === 'demo'}
              disabled={envManagedBirdNET}
              onclick={() => pickSourceKind('demo')}
            >
              <div class="sc-title">Demo Yard</div>
              <div class="sc-sub">Try with zero hardware</div>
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
              <button type="button" class="action-btn primary" disabled={probing} onclick={runProbe}>
                {probing ? 'Testing...' : 'Test Connection'}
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
                <strong>Confirm switch to Demo Yard?</strong> This will replace your live station (<code>{settings.birdnet_url}</code>) with simulated demo birds. Click <strong>Save</strong> again to confirm, or select <strong>BirdNET-Go</strong> above to keep your live station.
              {:else}
                ⚠ Your yard is currently connected to <code>{settings.birdnet_url}</code>. Saving <strong>Demo Yard</strong> will replace live detections with simulated birds.
              {/if}
            </div>
          {:else if probeResult}
            <div class="probe-msg" class:ok={probeResult.ok} class:err={!probeResult.ok}>
              {probeResult.ok ? '✓' : '✕'} {probeResult.msg}
            </div>
          {/if}
        {:else if step === 1}
          <p class="lead">
            Choose how PerchFrame looks on your kitchen counter or wall.{settings.setup_completed ? ' (Applies to House Style — custom room frames keep their own overrides.)' : ''}
          </p>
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
                    Showing only <strong>{ART_PACKS.find((p) => p.id === selectedPacks[0])?.name}</strong> — select more to mix styles automatically.
                  {:else}
                    Mixing <strong>{selectedPacks.length} of {ART_PACKS.length}</strong> selected styles across your display (customizable per slide in Studio).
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
                  class="art-card art-card-row"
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
                  </span>
                  <div class="art-copy">
                    <div class="sc-title">{pack.name}</div>
                    <div class="sc-sub">{pack.desc}</div>
                  </div>
                  <span class="wiz-check" class:on={isChecked} aria-hidden="true">{isChecked ? '✓' : ''}</span>
                </button>
              {/each}
            </div>
          </div>
        {:else if step === 2}
          <p class="lead">Configure audio, non-bird detections, and quiet hours for your House Style (identical to <strong>Yard → Frames</strong>).</p>

          <div class="row-between">
            <div>
              <div class="lbl">Speaker &amp; Arrival Chime</div>
              <div class="sub">Hide Play Call on speakerless frames, or play a soft chime when a new bird sings</div>
            </div>
            <div class="inline-row">
              <div class="seg">
                <button type="button" class:active={hasAudio} onclick={() => (hasAudio = true)}>Has Audio</button>
                <button
                  type="button"
                  class:active={!hasAudio}
                  onclick={() => {
                    hasAudio = false;
                    chime = false;
                  }}
                >
                  No Audio
                </button>
              </div>
              {#if hasAudio}
                <div class="seg">
                  <button type="button" class:active={!chime} onclick={() => (chime = false)}>Mute</button>
                  <button type="button" class:active={chime} onclick={() => (chime = true)}>Chime</button>
                </div>
              {/if}
            </div>
          </div>

          <div class="row-between">
            <div>
              <div class="lbl">Non-Bird Detections</div>
              <div class="sub">Coyotes, squirrels &amp; frogs heard on your bird station</div>
            </div>
            <div class="seg">
              <button type="button" class:active={critterMode === 'hide'} onclick={() => (critterMode = 'hide')}>Hide</button>
              <button type="button" class:active={critterMode === 'badge'} onclick={() => (critterMode = 'badge')}>Badge</button>
              <button type="button" class:active={critterMode === 'show'} onclick={() => (critterMode = 'show')}>Show</button>
            </div>
          </div>

          <div class="night-block">
            <div class="row-between">
              <div>
                <div class="lbl">Night Schedule</div>
                <div class="sub">
                  {#if nightMode === 'off'}
                    Disabled — stays awake all night
                  {:else if !weather?.available && (nightDimKind === 'sun' || nightWakeKind === 'sun')}
                    Auto-dims at local sunset and wakes at sunrise using your station location
                  {:else if wizNightWindow.active}
                    Today: Dim at {formatClockMinutes(wizNightWindow.dimMin)} · Wake at {formatClockMinutes(wizNightWindow.wakeMin)}
                  {:else}
                    Dim and wake times are identical — stays awake
                  {/if}
                </div>
              </div>
              <div class="seg">
                <button type="button" class:active={nightMode === 'off'} onclick={() => setWizNightEnabled(false)}>Off</button>
                <button type="button" class:active={nightMode !== 'off'} onclick={() => setWizNightEnabled(true)}>Scheduled</button>
              </div>
            </div>

            {#if nightMode !== 'off'}
              <div class="night-rules">
                <div class="night-rule-row">
                  <span class="rule-lbl">Dim</span>
                  <select
                    class="hour-sel"
                    aria-label="Dim trigger"
                    value={nightDimKind}
                    onchange={(e) => setWizDimKind((e.currentTarget as HTMLSelectElement).value as 'sun' | 'fixed')}
                  >
                    <option value="sun">Sunset</option>
                    <option value="fixed">Fixed time</option>
                  </select>
                  {#if nightDimKind === 'sun'}
                    <select class="hour-sel" aria-label="Sunset offset" bind:value={sunsetOffsetMin}>
                      {#each SUN_OFFSETS as o}
                        <option value={o.value}>{o.label}</option>
                      {/each}
                    </select>
                    {#if nightBoundsOpen || hasAnyNightBounds}
                      <label class="off-item">
                        <span>not before</span>
                        <select class="hour-sel" aria-label="Never dim before" bind:value={nightDimNotBefore}>
                          {#each DIM_BOUND_OPTIONS as o}
                            <option value={o.value}>{o.label}</option>
                          {/each}
                        </select>
                      </label>
                      <label class="off-item">
                        <span>not after</span>
                        <select class="hour-sel" aria-label="Never dim after" bind:value={nightDimNotAfter}>
                          {#each DIM_BOUND_OPTIONS as o}
                            <option value={o.value}>{o.label}</option>
                          {/each}
                        </select>
                      </label>
                    {/if}
                  {:else}
                    <select class="hour-sel" aria-label="Fixed dim hour" bind:value={nightStart}>
                      {#each HOURS as h}
                        <option value={h.value}>{h.label}</option>
                      {/each}
                    </select>
                  {/if}
                </div>

                <div class="night-rule-row">
                  <span class="rule-lbl">Wake</span>
                  <select
                    class="hour-sel"
                    aria-label="Wake trigger"
                    value={nightWakeKind}
                    onchange={(e) => setWizWakeKind((e.currentTarget as HTMLSelectElement).value as 'sun' | 'fixed')}
                  >
                    <option value="sun">Sunrise</option>
                    <option value="fixed">Fixed time</option>
                  </select>
                  {#if nightWakeKind === 'sun'}
                    <select class="hour-sel" aria-label="Sunrise offset" bind:value={sunriseOffsetMin}>
                      {#each SUN_OFFSETS as o}
                        <option value={o.value}>{o.label}</option>
                      {/each}
                    </select>
                    {#if nightBoundsOpen || hasAnyNightBounds}
                      <label class="off-item">
                        <span>not before</span>
                        <select class="hour-sel" aria-label="Never wake before" bind:value={nightWakeNotBefore}>
                          {#each WAKE_BOUND_OPTIONS as o}
                            <option value={o.value}>{o.label}</option>
                          {/each}
                        </select>
                      </label>
                      <label class="off-item">
                        <span>not after</span>
                        <select class="hour-sel" aria-label="Never wake after" bind:value={nightWakeNotAfter}>
                          {#each WAKE_BOUND_OPTIONS as o}
                            <option value={o.value}>{o.label}</option>
                          {/each}
                        </select>
                      </label>
                    {/if}
                  {:else}
                    <select class="hour-sel" aria-label="Fixed wake hour" bind:value={nightEnd}>
                      {#each HOURS as h}
                        <option value={h.value}>{h.label}</option>
                      {/each}
                    </select>
                  {/if}
                </div>

                {#if (nightDimKind === 'sun' || nightWakeKind === 'sun') && !hasAnyNightBounds}
                  <div>
                    <button type="button" class="link-btn" onclick={() => (nightBoundsOpen = !nightBoundsOpen)}>
                      {nightBoundsOpen ? 'Hide time limits' : '+ Add earliest / latest time limits'}
                    </button>
                  </div>
                {/if}
              </div>
            {/if}
          </div>

          <p class="sub">
            Using an Android photo frame?
            <a class="ext-link" href={localFlasherUrl} target="_blank" rel="noopener noreferrer">⚡ Flash PerchFrame Kiosk in your browser ↗</a>
            for zero-touch Wi-Fi discovery and hardware backlight sleep, or add a WallPanel / Fully Kiosk URL under <strong>Yard → Frames</strong>.
          </p>
        {:else}
          <p class="lead">Everything is ready. Open this address on any tablet, TV browser, or kiosk frame:</p>
          <div class="inline-row">
            <div class="url-box">{typeof window !== 'undefined' ? window.location.origin : 'http://perchframe:8082'}</div>
            <button type="button" class="action-btn" onclick={copyFrameUrl}>{copied ? 'Copied ✓' : 'Copy'}</button>
          </div>

          <div class="inline-row" style="flex-wrap:wrap;gap:8px">
            <a class="action-btn" href={localFlasherUrl} target="_blank" rel="noopener noreferrer">
              ⚡ Flash an Android Frame ↗
            </a>
            <span class="sub">Or pair a TRMNL / Raspberry Pi E-Ink display anytime under <strong>Yard → Frames</strong>.</span>
          </div>

          <div class="pin-suggest-box">
            <div class="row-between">
              <div>
                <div class="lbl-row">
                  <span class="lbl">Admin Passcode</span>
                  {#if envManagedPin}
                    <span class="sug-pill ok">Environment Managed</span>
                  {:else if hasPin && !removePinRequested}
                    <span class="sug-pill ok">✓ Active</span>
                  {:else}
                    <span class="sug-pill">Suggested · Optional</span>
                  {/if}
                </div>
                <div class="sub">
                  {#if envManagedPin}
                    Managed via <code>PERCHFRAME_ADMIN_PIN</code> environment variable.
                  {:else}
                    Protects Yard settings, remote frame controls, and Verify/Dismiss actions on shared Wi-Fi. Wall frames and Today/Badges views stay open.
                  {/if}
                </div>
              </div>
              {#if !envManagedPin && hasPin && !removePinRequested}
                <button
                  type="button"
                  class="action-btn"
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
                  class="action-btn"
                  onclick={() => {
                    removePinRequested = false;
                  }}
                >
                  Keep Existing Passcode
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
                    ? 'PIN will be removed on Save (or enter 4+ digits to set a new one)'
                    : hasPin
                      ? 'Enter new PIN (4+ digits) to change — leave blank to keep current'
                      : 'Optional PIN (4+ digits) — leave blank to keep LAN-open'
                }
              />
              {#if pinTooShort}
                <div class="pin-hint">Enter at least 4 digits, or clear the field to keep LAN-open.</div>
              {/if}
            {/if}
          </div>

          <p class="sub">You can pair more frames, configure Frigate or alerts, or update your passcode anytime under <strong>Yard → Settings</strong>.</p>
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
    max-width: 800px;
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
    color: var(--accent-ink);
    border-color: transparent;
  }

  .step-pill.done {
    color: var(--accent);
    border-color: var(--accent);
  }

  .wiz-body {
    padding: 18px 24px;
    display: flex;
    flex-direction: column;
    gap: 14px;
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
    padding: 9px 12px;
    border-radius: 12px;
    border: 1px solid var(--border);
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
    width: 12px;
    height: 12px;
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
    padding: 10px 13px;
    border-radius: 13px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    cursor: pointer;
    display: flex;
    flex-direction: column;
    gap: 3px;
    transition: border-color 0.15s ease, background 0.15s ease;
  }

  .source-card:hover:not(:disabled) {
    border-color: var(--accent);
  }

  .art-card:not(.active):hover {
    border-color: color-mix(in srgb, var(--text) 28%, var(--border));
  }

  .source-card.active,
  .art-card.active {
    border-color: var(--accent);
    background: color-mix(in srgb, var(--accent) 14%, var(--surface-2));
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
    padding: 11px 14px;
    border-radius: 12px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 15px;
    font-family: inherit;
  }

  .pin-suggest-box input[type='password'] {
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
    gap: 16px;
    flex-wrap: wrap;
  }

  .row-between > div:first-child {
    flex: 1;
    min-width: 200px;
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
    color: var(--accent-ink);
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

  .night-block {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .night-rules {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 12px 14px;
    border-radius: 12px;
    background: var(--surface-2);
    border: 1px solid var(--border);
  }

  .night-rule-row {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  .rule-lbl {
    width: 42px;
    font-size: 12px;
    font-weight: 700;
    color: var(--text);
    flex-shrink: 0;
  }

  .off-item {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    font-weight: 600;
    color: var(--muted);
  }

  .link-btn {
    border: 0;
    background: transparent;
    color: var(--accent);
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    padding: 0;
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
    padding: 14px 16px;
    border-radius: 14px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 16px;
    color: var(--accent);
    word-break: break-all;
  }

  .pin-suggest-box {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 14px 16px;
    border-radius: 14px;
    background: var(--surface-2);
    border: 1px solid var(--border);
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

  .art-card-row {
    flex-direction: row;
    align-items: center;
    gap: 12px;
  }

  .art-copy {
    display: flex;
    flex-direction: column;
    gap: 3px;
    min-width: 0;
    flex: 1;
  }

  .wiz-check {
    width: 22px;
    height: 22px;
    border-radius: 999px;
    border: 1.5px solid var(--border);
    background: var(--surface);
    color: var(--accent-ink);
    font-size: 12px;
    font-weight: 800;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    transition: background 0.15s ease, border-color 0.15s ease;
  }

  .wiz-check.on {
    background: var(--accent);
    border-color: var(--accent);
  }

  .wiz-art-thumb {
    width: 58px;
    height: 58px;
    border-radius: 11px;
    background: var(--surface);
    border: 1px solid var(--border);
    overflow: hidden;
    flex-shrink: 0;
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
    padding: 3px;
    box-sizing: border-box;
  }

  .wiz-art-thumb.cover img {
    object-fit: cover;
    padding: 0;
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
    color: var(--accent-ink);
    border-color: transparent;
  }

  .action-btn:disabled {
    opacity: 0.5;
    cursor: default;
  }

  @media (max-width: 640px) {
    .source-grid,
    .art-grid,
    .wiz-theme-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }
</style>
