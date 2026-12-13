<script lang="ts">
  import { onDestroy } from 'svelte';
  import QRCode from 'qrcode';
  import {
    controlFrameHardware,
    deleteFrame,
    lockAdmin,
    saveFrame,
    saveSettings,
    sendFrameCommand,
    setAdminPIN,
    setFrameBrightness,
    testAlertWebhook,
    unlockAdmin
  } from '../lib/api';
  import type { FrameProfile, MediaStyle, StateResponse, ThemeMode } from '../lib/types';

  interface Props {
    state: StateResponse;
    onUpdateFrame: (fp: FrameProfile) => Promise<void>;
    onReload: () => void;
    onPreviewNight: () => void;
    onOpenSetup: () => void;
  }

  let { state: data, onUpdateFrame, onReload, onOpenSetup }: Props = $props();

  type YardTab = 'overview' | 'frames' | 'integrations';
  let activeTab = $state<YardTab>('overview');
  let selectedFrameId = $state('');
  let newFrameName = $state('');
  let addingFrame = $state(false);
  let qrOpen = $state(false);
  let advancedOpen = $state(false);
  let frigateUrl = $state('');
  let frigateCameras = $state('');
  let ingestToken = $state('');
  let alertWebhookUrl = $state('');
  let alertLifeBird = $state(true);
  let alertRareBird = $state(true);
  let intSaved = $state(false);
  let intBusy = $state(false);
  let intMsg = $state('');
  let intErr = $state('');
  let deleteArmed = $state(false);
  let cmdNote = $state('');
  let cmdError = $state('');
  let copiedUrl = $state(false);
  let urlInputEl = $state<HTMLInputElement | null>(null);
  let wallpanelInput = $state('');
  let wallpanelSaved = $state(false);
  let renameInput = $state('');
  let renameSaved = $state(false);
  let brightnessVal = $state(200);
  let volumeVal = $state(50);
  let unlockInput = $state('');
  let unlockErr = $state('');
  let unlocking = $state(false);
  let newPinInput = $state('');
  let pinBusy = $state(false);
  let pinMsg = $state('');
  let pinErr = $state('');
  let qrDataUrl = $state('');
  let dragIdx = $state<number | null>(null);
  let dragOverIdx = $state<number | null>(null);

  let copyTimer: ReturnType<typeof setTimeout> | null = null;
  let wallpanelTimer: ReturnType<typeof setTimeout> | null = null;
  let cmdTimer: ReturnType<typeof setTimeout> | null = null;
  let deleteTimer: ReturnType<typeof setTimeout> | null = null;
  let patchQueue: Promise<void> = Promise.resolve();
  let draftFrame = $state<FrameProfile | null>(null);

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

  function shiftClock(label?: string, offMin = 0): string {
    if (!label) return '';
    const m = label.trim().match(/^(\d{1,2}):(\d{2})\s*(AM|PM)?$/i);
    if (!m) return label;
    let hr = Number(m[1]);
    const min = Number(m[2]);
    const ap = (m[3] || '').toUpperCase();
    if (ap === 'PM' && hr < 12) hr += 12;
    if (ap === 'AM' && hr === 12) hr = 0;
    const total = (((hr * 60 + min + offMin) % 1440) + 1440) % 1440;
    const nh = Math.floor(total / 60);
    const nm = total % 60;
    const suffix = nh >= 12 ? 'PM' : 'AM';
    return `${nh % 12 || 12}:${String(nm).padStart(2, '0')} ${suffix}`;
  }

  const ROTATE_HOURS = [1, 2, 4, 6, 12, 24];

  const ALL_STYLES: MediaStyle[] = ['paperbirb', 'classic', 'illustrated', 'photo'];

  const STYLE_LABELS: Record<MediaStyle, string> = {
    paperbirb: 'PaperBIRB',
    classic: 'Classic Cuts',
    illustrated: 'Inky Plates',
    photo: 'HD Photos'
  };

  const STYLE_DESCS: Record<MediaStyle, string> = {
    paperbirb: 'Layered cut-paper SVG birds with weather & seasonal props',
    classic: '1,500+ vintage 1800s hand-cut birds & botanical branches (Fugleramme)',
    illustrated: 'Hand-illustrated field-journal plates (205 species)',
    photo: 'High-resolution wildlife photography from iNaturalist & Wikipedia'
  };

  function allOrderedStyles(f: FrameProfile): MediaStyle[] {
    const enabled = currentPriority(f);
    const rest = ALL_STYLES.filter((st) => !enabled.includes(st));
    return [...enabled, ...rest];
  }

  function isStyleEnabled(f: FrameProfile, st: MediaStyle): boolean {
    return currentPriority(f).includes(st);
  }

  function toggleStyle(st: MediaStyle, enable: boolean) {
    const list = [...currentPriority(editingFrame)];
    if (enable) {
      if (!list.includes(st)) list.push(st);
    } else {
      if (list.length <= 1) return;
      const idx = list.indexOf(st);
      if (idx >= 0) list.splice(idx, 1);
    }
    void patchFrame({ media_priority: list, media_style: list[0] });
  }

  let effectiveFrameId = $derived(
    selectedFrameId && data.frames.some((f) => f.id === selectedFrameId) ? selectedFrameId : data.frame_id
  );

  let serverFrame = $derived<FrameProfile>(
    data.frames.find((f) => f.id === effectiveFrameId) ?? data.frame
  );

  let editingFrame = $derived<FrameProfile>(
    draftFrame && draftFrame.id === serverFrame.id ? draftFrame : serverFrame
  );
  let curNightMode = $derived<'off' | 'sun' | 'custom'>(
    editingFrame.night_mode ?? (editingFrame.night_start === editingFrame.night_end ? 'off' : 'custom')
  );
  let hasNaturalProps = $derived(editingFrame.props_mode === 'natural' || editingFrame.props_mode === 'fun');
  let hasFunProps = $derived(editingFrame.props_mode === 'fun' || editingFrame.props_mode === 'fun_only');

  function togglePropLayer(layer: 'natural' | 'fun') {
    const nextNat = layer === 'natural' ? !hasNaturalProps : hasNaturalProps;
    const nextFun = layer === 'fun' ? !hasFunProps : hasFunProps;
    const mode = nextNat && nextFun ? 'fun' : nextNat ? 'natural' : nextFun ? 'fun_only' : 'off';
    void patchFrame({ props_mode: mode });
  }

  let activeStreamCount = $derived(data.streams.filter((s) => s.active).length);
  let onlineFrameCount = $derived(data.frames.filter((f) => f.online).length);
  let originUrl = $derived(typeof window !== 'undefined' ? window.location.origin : 'http://perchframe:8082');
  let maxHourVal = $derived(Math.max(1, ...data.hourly));
  let peakHour = $derived.by(() => {
    let best = 0;
    let bestVal = 0;
    data.hourly.forEach((v, i) => {
      if (v > bestVal) {
        bestVal = v;
        best = i;
      }
    });
    if (bestVal === 0) return '--';
    return `${best % 12 || 12}${best >= 12 ? 'p' : 'a'}`;
  });

  let lastWpFrameKey = '';
  $effect(() => {
    const key = `${serverFrame.id}|${serverFrame.name}|${serverFrame.wallpanel_url ?? ''}`;
    if (key !== lastWpFrameKey) {
      lastWpFrameKey = key;
      wallpanelInput = serverFrame.wallpanel_url ?? '';
      renameInput = serverFrame.name ?? '';
      deleteArmed = false;
    }
  });

  let lastIntKey = '';
  $effect(() => {
    const st = data.settings;
    const key = `${st.frigate_url ?? ''}|${st.frigate_cameras ?? ''}|${st.ingest_token ?? ''}|${st.alert_webhook_url ?? ''}|${st.alert_on_life_bird ?? true}|${st.alert_on_rare ?? true}`;
    if (key !== lastIntKey) {
      lastIntKey = key;
      frigateUrl = st.frigate_url ?? '';
      frigateCameras = st.frigate_cameras ?? '';
      ingestToken = st.ingest_token ?? '';
      alertWebhookUrl = st.alert_webhook_url ?? '';
      alertLifeBird = st.alert_on_life_bird ?? true;
      alertRareBird = st.alert_on_rare ?? true;
    }
  });

  async function saveIntegrations() {
    intBusy = true;
    intErr = '';
    intMsg = '';
    try {
      await saveSettings({
        ...data.settings,
        frigate_url: frigateUrl.trim().replace(/\/+$/, ''),
        frigate_cameras: frigateCameras.trim(),
        ingest_token: ingestToken.trim(),
        alert_webhook_url: alertWebhookUrl.trim(),
        alert_on_life_bird: alertLifeBird,
        alert_on_rare: alertRareBird
      });
      intSaved = true;
      intMsg = 'Integrations saved';
      setTimeout(() => {
        intSaved = false;
        intMsg = '';
      }, 2200);
      onReload();
    } catch (e) {
      intErr = e instanceof Error ? e.message : 'Failed to save integrations';
    } finally {
      intBusy = false;
    }
  }

  async function runTestAlert() {
    intBusy = true;
    intErr = '';
    intMsg = '';
    try {
      const res = await testAlertWebhook(alertWebhookUrl.trim());
      if (res.ok) {
        intMsg = 'Test alert sent!';
      } else {
        intErr = res.error || 'Alert webhook failed';
      }
    } catch (e) {
      intErr = e instanceof Error ? e.message : 'Alert webhook failed';
    } finally {
      intBusy = false;
    }
  }

  $effect(() => {
    const url = shareUrl(editingFrame.id);
    if (!qrOpen || !url) return;
    QRCode.toDataURL(url, { width: 164, margin: 1, color: { dark: '#111814', light: '#ffffff' } })
      .then((out) => (qrDataUrl = out))
      .catch(() => (qrDataUrl = ''));
  });

  onDestroy(() => {
    if (copyTimer) clearTimeout(copyTimer);
    if (wallpanelTimer) clearTimeout(wallpanelTimer);
    if (cmdTimer) clearTimeout(cmdTimer);
    if (deleteTimer) clearTimeout(deleteTimer);
  });

  function currentPriority(f: FrameProfile): MediaStyle[] {
    if (f.media_priority && f.media_priority.length > 0) return f.media_priority;
    if (f.media_style === 'paperbirb') return ['paperbirb', 'illustrated', 'photo'];
    if (f.media_style === 'illustrated') return ['illustrated', 'paperbirb', 'photo'];
    return ['photo', 'paperbirb', 'illustrated'];
  }

  function formatMins(mins?: number): string {
    if (!mins || mins <= 0) return '';
    const h = Math.floor(mins / 60);
    const m = mins % 60;
    if (h > 0 && m > 0) return `${h}h ${m}m`;
    if (h > 0) return `${h}h`;
    return `${m}m`;
  }

  function shareUrl(id: string): string {
    const origin = typeof window !== 'undefined' ? window.location.origin : '';
    return id === 'default' ? origin : `${origin}/?frame=${encodeURIComponent(id)}`;
  }

  function patchFrame(partial: Partial<FrameProfile>): Promise<boolean> {
    cmdError = '';
    const next: FrameProfile = { ...editingFrame, ...partial };
    draftFrame = next;
    const run = patchQueue.then(async () => {
      try {
        await onUpdateFrame(next);
        if (draftFrame?.id === next.id) {
          draftFrame = null;
        }
        return true;
      } catch (e) {
        draftFrame = null;
        cmdError = e instanceof Error ? e.message : 'Failed to save frame setting';
        return false;
      }
    });
    patchQueue = run.then(() => undefined);
    return run;
  }

  function setTheme(theme: ThemeMode) {
    void patchFrame({ theme });
  }

  function movePriority(index: number, delta: number) {
    const list = [...currentPriority(editingFrame)];
    const target = index + delta;
    if (target < 0 || target >= list.length) return;
    [list[index], list[target]] = [list[target], list[index]];
    void patchFrame({ media_priority: list, media_style: list[0] });
  }

  function reorderPriority(fromIdx: number, toIdx: number) {
    if (fromIdx === toIdx) return;
    const list = [...currentPriority(editingFrame)];
    if (fromIdx < 0 || toIdx < 0 || fromIdx >= list.length || toIdx >= list.length) return;
    const [moved] = list.splice(fromIdx, 1);
    list.splice(toIdx, 0, moved);
    void patchFrame({ media_priority: list, media_style: list[0] });
  }

  function setNightMode(mode: 'off' | 'sun' | 'custom') {
    if (mode === 'off') {
      void patchFrame({ night_mode: 'off', night_start: 0, night_end: 0 });
    } else if (mode === 'sun') {
      void patchFrame({ night_mode: 'sun' });
    } else {
      const start = editingFrame.night_start === editingFrame.night_end ? 21 : editingFrame.night_start;
      const end = editingFrame.night_start === editingFrame.night_end ? 6 : editingFrame.night_end;
      void patchFrame({ night_mode: 'custom', night_start: start, night_end: end });
    }
  }

  async function saveFrameName() {
    const trimmed = renameInput.trim();
    if (!trimmed || trimmed === editingFrame.name) return;
    const ok = await patchFrame({ name: trimmed });
    if (ok) {
      renameSaved = true;
      setTimeout(() => (renameSaved = false), 1800);
    }
  }

  async function saveWallPanel() {
    const trimmed = wallpanelInput.trim().replace(/\/+$/, '');
    const ok = await patchFrame({ wallpanel_url: trimmed });
    if (ok) {
      wallpanelSaved = true;
      if (wallpanelTimer) clearTimeout(wallpanelTimer);
      wallpanelTimer = setTimeout(() => {
        wallpanelSaved = false;
      }, 2000);
    }
  }

  async function copyShareUrl() {
    const url = shareUrl(editingFrame.id);
    let ok = false;
    if (navigator.clipboard?.writeText) {
      try {
        await navigator.clipboard.writeText(url);
        ok = true;
      } catch {
        // Fallback below for non-HTTPS LAN origins
      }
    }
    if (!ok && urlInputEl) {
      urlInputEl.focus();
      urlInputEl.select();
      try {
        ok = document.execCommand('copy');
      } catch {
        ok = false;
      }
    }
    if (ok) {
      copiedUrl = true;
      if (copyTimer) clearTimeout(copyTimer);
      copyTimer = setTimeout(() => {
        copiedUrl = false;
      }, 2000);
    } else {
      cmdError = 'Select the Frame URL and copy manually';
    }
  }

  async function createNewFrame() {
    const name = newFrameName.trim();
    if (!name) return;
    cmdError = '';
    try {
      const created = await saveFrame(
        {
          ...data.frame,
          id: name,
          name,
          wallpanel_url: ''
        },
        true
      );
      newFrameName = '';
      addingFrame = false;
      selectedFrameId = created.id;
      qrOpen = true;
      onReload();
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Failed to create frame';
    }
  }

  async function handleDeleteClick() {
    if (editingFrame.id === 'default') return;
    if (!deleteArmed) {
      deleteArmed = true;
      if (deleteTimer) clearTimeout(deleteTimer);
      deleteTimer = setTimeout(() => (deleteArmed = false), 4500);
      return;
    }
    cmdError = '';
    try {
      await deleteFrame(editingFrame.id);
      deleteArmed = false;
      selectedFrameId = 'default';
      onReload();
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Failed to delete frame';
    }
  }

  async function remoteCmd(action: 'view' | 'reload' | 'night' | 'wake', view?: string) {
    cmdError = '';
    try {
      await sendFrameCommand(editingFrame.id, action, view);
      cmdNote = `Sent "${view || action}" to ${editingFrame.name}`;
      if (cmdTimer) clearTimeout(cmdTimer);
      cmdTimer = setTimeout(() => (cmdNote = ''), 2400);
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Command failed';
    }
  }

  async function applyBrightness(level: number) {
    brightnessVal = level;
    cmdError = '';
    try {
      await setFrameBrightness(editingFrame.id, level);
      const pct = Math.round((level / 255) * 100);
      cmdNote = `Set ${editingFrame.name} brightness to ${pct}%`;
      if (cmdTimer) clearTimeout(cmdTimer);
      cmdTimer = setTimeout(() => (cmdNote = ''), 2400);
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Brightness command failed';
    }
  }

  async function runHardware(action: 'screen_off' | 'wake' | 'volume', value = 0) {
    if (action === 'volume') volumeVal = value;
    cmdError = '';
    try {
      await controlFrameHardware(editingFrame.id, action, value);
      cmdNote =
        action === 'volume'
          ? `Set ${editingFrame.name} volume to ${value}%`
          : `Sent "${action === 'screen_off' ? 'Screen Off' : 'Wake'}" to ${editingFrame.name}`;
      if (cmdTimer) clearTimeout(cmdTimer);
      cmdTimer = setTimeout(() => (cmdNote = ''), 2400);
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Hardware command failed';
    }
  }

  async function handleUnlock() {
    unlocking = true;
    unlockErr = '';
    try {
      await unlockAdmin(unlockInput);
      unlockInput = '';
      onReload();
    } catch (e) {
      unlockErr = e instanceof Error ? e.message : 'Incorrect passcode';
    } finally {
      unlocking = false;
    }
  }

  async function handleLock() {
    await lockAdmin();
    onReload();
  }

  async function handleSavePIN(pinVal: string) {
    pinBusy = true;
    pinMsg = '';
    pinErr = '';
    try {
      await setAdminPIN(pinVal);
      newPinInput = '';
      pinMsg = pinVal ? 'Admin passcode enabled' : 'Admin passcode removed';
      setTimeout(() => (pinMsg = ''), 2600);
      onReload();
    } catch (e) {
      pinErr = e instanceof Error ? e.message : 'Failed to update passcode';
    } finally {
      pinBusy = false;
    }
  }
</script>

<section class="yard">
  {#if data.has_pin && !data.admin_unlocked}
    <div class="lock-gate">
      <div class="card lock-card">
        <div class="kicker">Admin Access</div>
        <h2>Unlock {data.title}</h2>
        <p class="st-sub">Enter your Admin passcode to manage frames, integrations, and hardware controls.</p>
        <div class="wp-group">
          <input
            class="wp-input"
            type="password"
            placeholder="Admin passcode"
            bind:value={unlockInput}
            onkeydown={(e) => e.key === 'Enter' && handleUnlock()}
          />
          <button class="action-btn primary" disabled={unlocking || !unlockInput.trim()} onclick={handleUnlock}>
            {unlocking ? 'Unlocking...' : 'Unlock'}
          </button>
        </div>
        {#if unlockErr}<div class="cmd-err">{unlockErr}</div>{/if}
      </div>
    </div>
  {:else}
  <div class="yard-shell">
    <header class="yard-hdr">
      <div class="yard-title">
        <h1>{data.title}</h1>
        <div class="yard-status">
          <span class="dot-sm" class:on={data.birdnet_online}></span>
          <span>{data.birdnet_online ? 'Source Online' : 'Source Offline'}</span>
          <span class="sep">·</span>
          <span>{onlineFrameCount}/{data.frames.length} {data.frames.length === 1 ? 'frame' : 'frames'} live</span>
          {#if data.has_pin}
            <span class="sep">·</span>
            <button type="button" class="link-btn" onclick={handleLock}>Lock Admin</button>
          {/if}
        </div>
      </div>

      <div class="yard-tabs" role="tablist" aria-label="Yard sections">
        <button
          role="tab"
          aria-selected={activeTab === 'overview'}
          class:active={activeTab === 'overview'}
          onclick={() => (activeTab = 'overview')}
        >
          Overview
        </button>
        <button
          role="tab"
          aria-selected={activeTab === 'frames'}
          class:active={activeTab === 'frames'}
          onclick={() => (activeTab = 'frames')}
        >
          Frames <span class="tab-count">{data.frames.length}</span>
        </button>
        <button
          role="tab"
          aria-selected={activeTab === 'integrations'}
          class:active={activeTab === 'integrations'}
          onclick={() => (activeTab = 'integrations')}
        >
          Integrations
        </button>
      </div>
    </header>

    {#if activeTab === 'overview'}
      <div class="overview-grid">
        <div class="col">
          <div class="card">
            <div class="panel-hdr">
              <h2>Backyard Activity</h2>
              <span>{data.date_label}</span>
            </div>

            <div class="kpis kpis-4">
              <div class="kpi">
                <div class="num">{data.species_today}</div>
                <div class="lbl">Species Today</div>
              </div>
              <div class="kpi">
                <div class="num">{data.detections_today}</div>
                <div class="lbl">Calls Logged</div>
              </div>
              <div class="kpi">
                <div class="num">{peakHour}</div>
                <div class="lbl">Peak Hour</div>
              </div>
              <div class="kpi">
                <div class="num">{data.life_list_count}</div>
                <div class="lbl">Life List</div>
              </div>
            </div>

            <div class="sub-hdr">Hourly Dawn Chorus (5 AM – 9 PM)</div>
            <div class="chart" role="img" aria-label={`Hourly calls chart, peak at ${peakHour}`}>
              {#each Array.from({ length: 17 }, (_, i) => i + 5) as hr}
                {@const count = data.hourly[hr] ?? 0}
                {@const pct = Math.round((count / maxHourVal) * 100)}
                <div class="bar-col" title={`${hr % 12 || 12}${hr >= 12 ? ' PM' : ' AM'}: ${count} calls`}>
                  <div class="bar" style:height={`${Math.max(4, pct)}%`}></div>
                  <div class="bar-lbl">{hr % 3 === 0 ? `${hr % 12 || 12}${hr >= 12 ? 'p' : 'a'}` : ''}</div>
                </div>
              {/each}
            </div>
          </div>

          <div class="card">
            <div class="panel-hdr">
              <h2>Live Microphones</h2>
              <span>{activeStreamCount}/{data.streams.length} live</span>
            </div>
            <div class="streams">
              {#each data.streams as st}
                <div class="stream-row">
                  <span>{st.name}</span>
                  <span class="stream-state" style:color={st.active ? 'var(--accent)' : 'var(--danger)'}>
                    <span class="live-dot" style:background={st.active ? '#4ade80' : '#f87171'}></span>
                    {st.active ? 'Live' : 'Offline'}
                  </span>
                </div>
              {:else}
                <div class="empty-note">No go2rtc microphone streams configured yet.</div>
              {/each}
            </div>
          </div>
        </div>

        <div class="col">
          <div class="card">
            <div class="panel-hdr">
              <h2>Quick Frame Control</h2>
              <button class="action-btn" onclick={() => (activeTab = 'frames')}>Configure →</button>
            </div>

            <div class="frame-tabs">
              {#each data.frames as f (f.id)}
                <button
                  class="frame-chip"
                  class:active={f.id === editingFrame.id}
                  onclick={() => (selectedFrameId = f.id)}
                >
                  <span class="dot-sm" class:on={f.online}></span>
                  <span>{f.name}</span>
                  {#if f.id === data.frame_id}
                    <span class="this-tag">this</span>
                  {/if}
                </button>
              {/each}
            </div>

            {#if cmdError || cmdNote}
              <div class="status-msg" class:err={Boolean(cmdError)}>{cmdError || cmdNote}</div>
            {/if}

            <div class="remote-grid">
              <button class="action-btn" onclick={() => remoteCmd('view', 'gallery')}>Gallery</button>
              <button class="action-btn" onclick={() => remoteCmd('view', 'shadowbox')}>Shadowbox</button>
              <button class="action-btn" onclick={() => remoteCmd('view', 'journal')}>Journal</button>
              <button class="action-btn" onclick={() => remoteCmd('view', 'species')}>Species</button>
              <button class="action-btn" onclick={() => remoteCmd('night')}>Night</button>
              <button class="action-btn" onclick={() => remoteCmd('wake')}>Wake</button>
              <button class="action-btn" onclick={() => remoteCmd('reload')}>Reload</button>
            </div>

            {#if editingFrame.native_app || editingFrame.wallpanel_url}
              <div class="brt-box">
                <div class="brt-hdr">
                  <span class="st-title">Screen Brightness {editingFrame.native_app ? '· PerchFrame App' : ''}</span>
                  <span class="st-sub">{Math.round((brightnessVal / 255) * 100)}%</span>
                </div>
                <input
                  class="brt-slider"
                  type="range"
                  min="10"
                  max="255"
                  step="5"
                  value={brightnessVal}
                  aria-label="Screen brightness"
                  oninput={(e) => (brightnessVal = Number((e.currentTarget as HTMLInputElement).value))}
                  onchange={(e) => applyBrightness(Number((e.currentTarget as HTMLInputElement).value))}
                />
                <div class="brt-presets">
                  <button class="action-btn" onclick={() => applyBrightness(12)}>Night</button>
                  <button class="action-btn" onclick={() => applyBrightness(75)}>Low</button>
                  <button class="action-btn" onclick={() => applyBrightness(180)}>Day</button>
                  <button class="action-btn" onclick={() => applyBrightness(255)}>Max</button>
                </div>
                <div class="brt-hdr" style="margin-top:4px">
                  <span class="st-title">Speaker Volume</span>
                  <span class="st-sub">{volumeVal}%</span>
                </div>
                <input
                  class="brt-slider"
                  type="range"
                  min="0"
                  max="100"
                  step="5"
                  value={volumeVal}
                  aria-label="Speaker volume"
                  oninput={(e) => (volumeVal = Number((e.currentTarget as HTMLInputElement).value))}
                  onchange={(e) => runHardware('volume', Number((e.currentTarget as HTMLInputElement).value))}
                />
                <div class="brt-presets" style="grid-template-columns: repeat(2, minmax(0, 1fr))">
                  <button class="action-btn" onclick={() => runHardware('screen_off')}>Screen Off</button>
                  <button class="action-btn" onclick={() => runHardware('wake')}>Screen On</button>
                </div>
              </div>
            {:else}
              <div class="empty-note">
                Brightness, volume &amp; Screen Off require an Android WallPanel or Fully Kiosk address on this frame —
                <button
                  type="button"
                  class="link-btn"
                  onclick={() => {
                    activeTab = 'frames';
                    advancedOpen = true;
                  }}
                >
                  Set up →
                </button>
              </div>
            {/if}
          </div>

          {#if data.weather?.available}
            <div class="card">
              <div class="panel-hdr">
                <h2>Backyard Weather</h2>
                <span>{data.weather.condition}</span>
              </div>
              <div class="kpis">
                <div class="kpi">
                  <div class="num">{Math.round(data.weather.temp_f)}°F</div>
                  <div class="lbl">Current</div>
                </div>
                <div class="kpi">
                  <div class="num">{data.weather.sunrise || '--'}</div>
                  <div class="lbl">Sunrise</div>
                </div>
                <div class="kpi">
                  <div class="num">{data.weather.sunset || '--'}</div>
                  <div class="lbl">Sunset</div>
                </div>
              </div>
            </div>
          {/if}
        </div>
      </div>
    {:else if activeTab === 'frames'}
      <div class="single-col">
        <div class="card">
          <div class="panel-hdr">
            <h2>Select Frame</h2>
            <div class="hdr-actions">
              <button class="action-btn" onclick={() => (addingFrame = !addingFrame)}>+ Add Frame</button>
            </div>
          </div>

          {#if addingFrame}
            <div class="add-row">
              <input
                type="text"
                bind:value={newFrameName}
                placeholder="e.g. Kitchen Counter or Living Room TV"
                onkeydown={(e) => e.key === 'Enter' && createNewFrame()}
              />
              <button class="action-btn primary" onclick={createNewFrame}>Create</button>
            </div>
          {/if}

          <div class="frame-tabs">
            {#each data.frames as f (f.id)}
              <button
                class="frame-chip"
                class:active={f.id === editingFrame.id}
                onclick={() => (selectedFrameId = f.id)}
              >
                <span class="dot-sm" class:on={f.online}></span>
                <span>{f.name}</span>
                {#if f.id === data.frame_id}
                  <span class="this-tag">this</span>
                {/if}
              </button>
            {/each}
          </div>

          <div class="url-strip">
            <span class="url-lbl">Name:</span>
            <input
              class="url-input"
              type="text"
              bind:value={renameInput}
              aria-label="Frame display name"
              onkeydown={(e) => e.key === 'Enter' && saveFrameName()}
            />
            <button
              class="action-btn copy-btn"
              disabled={!renameInput.trim() || renameInput.trim() === editingFrame.name}
              onclick={saveFrameName}
            >
              {renameSaved ? 'Saved ✓' : 'Rename'}
            </button>
          </div>

          <div class="url-strip">
            <span class="url-lbl">Pair:</span>
            <input
              bind:this={urlInputEl}
              class="url-input"
              type="text"
              readonly
              value={shareUrl(editingFrame.id)}
              aria-label="Frame URL"
              onclick={(e) => (e.currentTarget as HTMLInputElement).select()}
            />
            <button class="action-btn copy-btn" onclick={copyShareUrl}>
              {copiedUrl ? 'Copied ✓' : 'Copy'}
            </button>
            <button class="action-btn copy-btn" class:primary={qrOpen} onclick={() => (qrOpen = !qrOpen)}>
              QR
            </button>
          </div>

          {#if qrOpen}
            <div class="qr-pair top-qr">
              {#if qrDataUrl}
                <img class="qr-img" src={qrDataUrl} alt={`QR code for ${editingFrame.name}`} />
              {/if}
              <div class="qr-meta">
                <div class="st-title">Scan to open {editingFrame.name}</div>
                <div class="st-sub">Point a tablet or phone camera at this code to pair it instantly.</div>
              </div>
            </div>
          {/if}
        </div>

    <div class="card">
      <div class="panel-hdr">
        <h2>Appearance</h2>
        <span>{editingFrame.name}</span>
      </div>

      <div class="settings">
        <div class="setting-row">
          <div>
            <div class="st-title">Default View</div>
            <div class="st-sub">What this frame opens to</div>
          </div>
          <div class="seg">
            <button class:active={editingFrame.default_view === 'gallery'} onclick={() => patchFrame({ default_view: 'gallery' })}>Gallery</button>
            <button class:active={editingFrame.default_view === 'shadowbox'} onclick={() => patchFrame({ default_view: 'shadowbox' })}>Shadowbox</button>
            <button class:active={editingFrame.default_view === 'journal'} onclick={() => patchFrame({ default_view: 'journal' })}>Journal</button>
            <button class:active={editingFrame.default_view === 'species'} onclick={() => patchFrame({ default_view: 'species' })}>Species</button>
          </div>
        </div>

        <div class="setting-row">
          <div>
            <div class="st-title">Theme</div>
            <div class="st-sub">Dark Gallery or Museum Paper</div>
          </div>
          <div class="seg">
            <button class:active={editingFrame.theme === 'dark'} onclick={() => setTheme('dark')}>Dark</button>
            <button class:active={editingFrame.theme === 'paper'} onclick={() => setTheme('paper')}>Paper</button>
          </div>
        </div>

        <div class="setting-row">
          <div>
            <div class="st-title">UI Scale</div>
            <div class="st-sub">Make text and touch targets larger for frames or wall TVs</div>
          </div>
          <div class="seg">
            <button class:active={(editingFrame.ui_scale ?? 100) === 85} onclick={() => patchFrame({ ui_scale: 85 })}>85%</button>
            <button class:active={(editingFrame.ui_scale ?? 100) === 100} onclick={() => patchFrame({ ui_scale: 100 })}>100%</button>
            <button class:active={(editingFrame.ui_scale ?? 100) === 115} onclick={() => patchFrame({ ui_scale: 115 })}>115%</button>
            <button class:active={(editingFrame.ui_scale ?? 100) === 130} onclick={() => patchFrame({ ui_scale: 130 })}>130%</button>
          </div>
        </div>

        <div class="setting-row col-row">
          <div class="row-top">
            <div>
              <div class="st-title">Bird Artwork</div>
              <div class="st-sub">
                {#if editingFrame.media_mode === 'rotate'}
                  {@const actStyle = editingFrame.active_media_style ?? (editingFrame.id === data.frame_id ? data.active_media_style : undefined)}
                  {@const rotMin = editingFrame.media_rotate_in_min ?? (editingFrame.id === data.frame_id ? data.media_rotate_in_min : undefined)}
                  {#if actStyle}
                    Now showing {STYLE_LABELS[actStyle]}{rotMin ? ` · switches in ${formatMins(rotMin)}` : ''} · drag to set fallback order
                  {:else}
                    Rotates enabled packs every {editingFrame.media_rotate_hours || 4}h · drag to set fallback order
                  {/if}
                {:else}
                  Drag to set your preferred style — missing birds fall back to the next one
                {/if}
              </div>
            </div>
            <div class="ctrl-group">
              <div class="seg">
                <button class:active={editingFrame.media_mode !== 'rotate'} onclick={() => patchFrame({ media_mode: 'priority' })}>Ordered</button>
                <button
                  class:active={editingFrame.media_mode === 'rotate'}
                  onclick={() => patchFrame({ media_mode: 'rotate', media_rotate_hours: editingFrame.media_rotate_hours || 4 })}
                >
                  Auto-Rotate
                </button>
              </div>
              {#if editingFrame.media_mode === 'rotate'}
                <select
                  class="hour-sel"
                  aria-label="Theme rotation interval"
                  value={editingFrame.media_rotate_hours || 4}
                  onchange={(e) => patchFrame({ media_rotate_hours: Number((e.currentTarget as HTMLSelectElement).value) })}
                >
                  {#each ROTATE_HOURS as hr}
                    <option value={hr}>Every {hr}h</option>
                  {/each}
                </select>
                <button
                  class="action-btn"
                  onclick={() => patchFrame({ media_rotate_offset: (editingFrame.media_rotate_offset ?? 0) + 1 })}
                >
                  Shuffle
                </button>
              {/if}
            </div>
          </div>

          <div class="art-stack" role="list" aria-label="Bird artwork sources">
            {#each allOrderedStyles(editingFrame) as st (st)}
              {@const enabled = isStyleEnabled(editingFrame, st)}
              {@const enabledList = currentPriority(editingFrame)}
              {@const enabledIdx = enabledList.indexOf(st)}
              {@const isRotate = editingFrame.media_mode === 'rotate'}
              {@const actStyle = editingFrame.active_media_style ?? (editingFrame.id === data.frame_id ? data.active_media_style : undefined)}
              {@const isActiveNow = isRotate && actStyle === st}
              {@const canDrag = enabled}
              <div
                class="art-row"
                class:off={!enabled}
                class:is-primary={(!isRotate && enabledIdx === 0) || isActiveNow}
                class:dragging={dragIdx === enabledIdx && canDrag}
                class:drag-over={dragOverIdx === enabledIdx && dragIdx !== enabledIdx && canDrag}
                role="listitem"
                draggable={canDrag}
                ondragstart={(e) => {
                  if (!canDrag) return;
                  dragIdx = enabledIdx;
                  e.dataTransfer?.setData('text/plain', String(enabledIdx));
                  if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move';
                }}
                ondragover={(e) => {
                  if (!canDrag) return;
                  e.preventDefault();
                  dragOverIdx = enabledIdx;
                  if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
                }}
                ondragleave={() => {
                  if (dragOverIdx === enabledIdx) dragOverIdx = null;
                }}
                ondrop={(e) => {
                  if (!canDrag) return;
                  e.preventDefault();
                  if (dragIdx !== null) reorderPriority(dragIdx, enabledIdx);
                  dragIdx = null;
                  dragOverIdx = null;
                }}
                ondragend={() => {
                  dragIdx = null;
                  dragOverIdx = null;
                }}
              >
                <div class="art-main">
                  <div class="art-left">
                    {#if canDrag}
                      <span class="prio-grip" aria-hidden="true">⋮⋮</span>
                    {/if}
                    <div class="art-text">
                      <div class="art-title-line">
                        <span class="art-name">{STYLE_LABELS[st]}</span>
                        {#if !isRotate && enabled}
                          <span class="art-badge" class:primary={enabledIdx === 0}>
                            {enabledIdx === 0 ? 'Primary' : `Fallback ${enabledIdx}`}
                          </span>
                        {:else if isActiveNow}
                          <span class="art-badge primary">Active Now</span>
                        {/if}
                      </div>
                      <div class="art-desc">{STYLE_DESCS[st]}</div>
                    </div>
                  </div>

                  <div class="art-right">
                    {#if canDrag && enabledList.length > 1}
                      <button
                        type="button"
                        class="prio-mv"
                        disabled={enabledIdx === 0}
                        aria-label={`Move ${STYLE_LABELS[st]} up`}
                        onclick={() => movePriority(enabledIdx, -1)}
                      >
                        ▲
                      </button>
                      <button
                        type="button"
                        class="prio-mv"
                        disabled={enabledIdx === enabledList.length - 1}
                        aria-label={`Move ${STYLE_LABELS[st]} down`}
                        onclick={() => movePriority(enabledIdx, 1)}
                      >
                        ▼
                      </button>
                    {/if}
                    <button
                      type="button"
                      role="switch"
                      aria-checked={enabled}
                      aria-label={`${enabled ? 'Disable' : 'Enable'} ${STYLE_LABELS[st]}`}
                      class="switch"
                      class:on={enabled}
                      disabled={enabled && enabledList.length <= 1}
                      onclick={() => toggleStyle(st, !enabled)}
                    >
                      <span class="switch-knob"></span>
                    </button>
                  </div>
                </div>

                {#if st === 'paperbirb' && enabled}
                  <div class="art-sub-opts">
                    <span class="sub-opt-lbl">Props:</span>
                    <button
                      type="button"
                      class="prop-chip"
                      class:active={hasNaturalProps}
                      aria-pressed={hasNaturalProps}
                      onclick={() => togglePropLayer('natural')}
                    >
                      {hasNaturalProps ? '✓ ' : ''}Natural &amp; Weather
                    </button>
                    <button
                      type="button"
                      class="prop-chip"
                      class:active={hasFunProps}
                      aria-pressed={hasFunProps}
                      onclick={() => togglePropLayer('fun')}
                    >
                      {hasFunProps ? '✓ ' : ''}Fun &amp; Seasonal
                    </button>
                  </div>
                {/if}
              </div>
            {/each}
          </div>
        </div>
      </div>
    </div>

    <div class="card">
      <div class="panel-hdr">
        <h2>Kiosk, Audio &amp; Critters</h2>
        <span>{editingFrame.name}</span>
      </div>

      <div class="settings">
        <div class="setting-row">
          <div>
            <div class="st-title">Speaker / Audio</div>
            <div class="st-sub">Hide Play Call &amp; chime controls on speakerless frames</div>
          </div>
          <div class="seg">
            <button class:active={editingFrame.has_audio !== false} onclick={() => patchFrame({ has_audio: true })}>Has Audio</button>
            <button class:active={editingFrame.has_audio === false} onclick={() => patchFrame({ has_audio: false, chime: false })}>No Audio</button>
          </div>
        </div>

        <div class="setting-row">
          <div>
            <div class="st-title">Non-Bird Detections</div>
            <div class="st-sub">Coyotes, squirrels &amp; frogs heard by BirdNET-Go</div>
          </div>
          <div class="seg">
            <button class:active={editingFrame.critter_mode === 'hide'} onclick={() => patchFrame({ critter_mode: 'hide' })}>Hide</button>
            <button class:active={(editingFrame.critter_mode ?? 'badge') === 'badge'} onclick={() => patchFrame({ critter_mode: 'badge' })}>🐾 Badge</button>
            <button class:active={editingFrame.critter_mode === 'show'} onclick={() => patchFrame({ critter_mode: 'show' })}>Show</button>
          </div>
        </div>

        <div class="setting-row">
          <div>
            <div class="st-title">{editingFrame.has_audio !== false ? 'Slide Rotate & Chime' : 'Slide Rotate'}</div>
            <div class="st-sub">Gallery interval (sec){editingFrame.has_audio !== false ? ' & soft arrival chime' : ''}</div>
          </div>
          <div class="ctrl-group">
            <div class="seg">
              <button class:active={editingFrame.rotate_sec === 12} onclick={() => patchFrame({ rotate_sec: 12 })}>12s</button>
              <button class:active={editingFrame.rotate_sec === 20} onclick={() => patchFrame({ rotate_sec: 20 })}>20s</button>
              <button class:active={editingFrame.rotate_sec === 45} onclick={() => patchFrame({ rotate_sec: 45 })}>45s</button>
            </div>
            {#if editingFrame.has_audio !== false}
              <div class="seg">
                <button class:active={!editingFrame.chime} onclick={() => patchFrame({ chime: false })}>Mute</button>
                <button class:active={editingFrame.chime} onclick={() => patchFrame({ chime: true })}>Chime</button>
              </div>
            {/if}
          </div>
        </div>

        <div class="setting-row col-row">
          <div class="row-top">
            <div>
              <div class="st-title">Night Schedule</div>
              <div class="st-sub">
                {#if curNightMode === 'off'}
                  Disabled — stays awake all night
                {:else if curNightMode === 'sun'}
                  {#if data.weather?.available && data.weather.sunset && data.weather.sunrise}
                    Dim at {shiftClock(data.weather.sunset, editingFrame.sunset_offset_min ?? 0)} · Wake at {shiftClock(data.weather.sunrise, editingFrame.sunrise_offset_min ?? 0)}
                  {:else}
                    Follows local sunset &amp; sunrise via BirdNET-Go location
                  {/if}
                {:else}
                  Custom schedule {HOURS[editingFrame.night_start]?.label ?? '9 PM'} – {HOURS[editingFrame.night_end]?.label ?? '6 AM'}
                {/if}
              </div>
            </div>
            <div class="ctrl-group">
              <div class="seg">
                <button class:active={curNightMode === 'off'} onclick={() => setNightMode('off')}>Off</button>
                <button class:active={curNightMode === 'sun'} onclick={() => setNightMode('sun')}>Sunset–Sunrise</button>
                <button class:active={curNightMode === 'custom'} onclick={() => setNightMode('custom')}>Custom</button>
              </div>
            </div>
          </div>
          {#if curNightMode === 'sun'}
            <div class="sun-offsets">
              <label class="off-item">
                <span>Sunset</span>
                <select
                  class="hour-sel"
                  aria-label="Sunset offset"
                  value={editingFrame.sunset_offset_min ?? 0}
                  onchange={(e) => patchFrame({ night_mode: 'sun', sunset_offset_min: Number((e.currentTarget as HTMLSelectElement).value) })}
                >
                  {#each SUN_OFFSETS as o}
                    <option value={o.value}>{o.label}</option>
                  {/each}
                </select>
              </label>
              <label class="off-item">
                <span>Sunrise</span>
                <select
                  class="hour-sel"
                  aria-label="Sunrise offset"
                  value={editingFrame.sunrise_offset_min ?? 0}
                  onchange={(e) => patchFrame({ night_mode: 'sun', sunrise_offset_min: Number((e.currentTarget as HTMLSelectElement).value) })}
                >
                  {#each SUN_OFFSETS as o}
                    <option value={o.value}>{o.label}</option>
                  {/each}
                </select>
              </label>
            </div>
          {:else if curNightMode === 'custom'}
            <div class="sun-offsets">
              <select
                class="hour-sel"
                aria-label="Night mode start hour"
                value={editingFrame.night_start}
                onchange={(e) => patchFrame({ night_mode: 'custom', night_start: Number((e.currentTarget as HTMLSelectElement).value) })}
              >
                {#each HOURS as h}
                  <option value={h.value}>{h.label}</option>
                {/each}
              </select>
              <span class="to-lbl">to</span>
              <select
                class="hour-sel"
                aria-label="Night mode end hour"
                value={editingFrame.night_end}
                onchange={(e) => patchFrame({ night_mode: 'custom', night_end: Number((e.currentTarget as HTMLSelectElement).value) })}
              >
                {#each HOURS as h}
                  <option value={h.value}>{h.label}</option>
                {/each}
              </select>
            </div>
          {/if}
        </div>

        <div class="setting-row">
          <div>
            <div class="st-title">Non-Touch Kiosk (Hide Dock)</div>
            <div class="st-sub">Clean frameless mode for TVs &amp; monitors</div>
          </div>
          <div class="seg">
            <button class:active={!editingFrame.hide_dock} onclick={() => patchFrame({ hide_dock: false })}>Show</button>
            <button class:active={editingFrame.hide_dock} onclick={() => patchFrame({ hide_dock: true })}>Hide</button>
          </div>
        </div>

        <div class="setting-row">
          <div>
            <div class="st-title">Display Lock (Guest Safe)</div>
            <div class="st-sub">Hides the Yard tab on this physical frame so guests cannot change settings</div>
          </div>
          <div class="seg">
            <button class:active={!editingFrame.lock_frame} onclick={() => patchFrame({ lock_frame: false })}>Unlocked</button>
            <button class:active={Boolean(editingFrame.lock_frame)} onclick={() => patchFrame({ lock_frame: true })}>Locked</button>
          </div>
        </div>

        <div class="setting-row">
          <div>
            <div class="st-title">TV Art Mode (Museum Mat)</div>
            <div class="st-sub">Adds a framed gallery mat border around Gallery view</div>
          </div>
          <div class="seg">
            <button class:active={!editingFrame.tv_mat} onclick={() => patchFrame({ tv_mat: false })}>Off</button>
            <button class:active={Boolean(editingFrame.tv_mat)} onclick={() => patchFrame({ tv_mat: true })}>Framed Mat</button>
          </div>
        </div>
      </div>
    </div>

    <div class="card">
      <button
        type="button"
        class="adv-toggle"
        aria-expanded={advancedOpen}
        onclick={() => (advancedOpen = !advancedOpen)}
      >
        <span>Advanced · Android Backlight Dimming{editingFrame.id !== 'default' ? ', Delete' : ''}</span>
        <span>{advancedOpen ? '▾' : '▸'}</span>
      </button>

      {#if advancedOpen}
        <div class="settings">
          <div class="setting-row col-row">
            <div>
              <div class="st-title">Auto-Dim Android Screen (WallPanel / Fully Kiosk)</div>
              <div class="st-sub">Optional. Enter this Android frame's WallPanel (<code>:2971</code>) or Fully Kiosk (<code>:2323/?password=...</code>) address so PerchFrame can dim and wake the physical backlight at night.</div>
            </div>
            <div class="wp-group">
              <input
                class="wp-input"
                type="text"
                placeholder="http://tablet-ip:2971 or http://tablet-ip:2323/?password=..."
                bind:value={wallpanelInput}
                onkeydown={(e) => e.key === 'Enter' && saveWallPanel()}
              />
              <button
                class="action-btn"
                disabled={wallpanelInput.trim().replace(/\/+$/, '') === (editingFrame.wallpanel_url ?? '')}
                onclick={saveWallPanel}
              >
                {wallpanelSaved ? 'Saved ✓' : 'Save'}
              </button>
            </div>
          </div>

          {#if editingFrame.id !== 'default'}
            <div class="danger-zone">
              <div>
                <div class="st-title" style="color:var(--danger)">Delete {editingFrame.name}</div>
                <div class="st-sub">Removes this frame profile (never deletes BirdNET-Go detections)</div>
              </div>
              <button
                class="action-btn danger"
                class:armed={deleteArmed}
                onclick={handleDeleteClick}
              >
                {deleteArmed ? 'Confirm Delete' : 'Delete Frame'}
              </button>
            </div>
          {/if}
        </div>
      {/if}
    </div>
      </div>
    {:else}
      <div class="single-col">
        <div class="card">
          <div class="panel-hdr">
            <h2>Primary Bird Source</h2>
            <button class="action-btn" onclick={onOpenSetup}>Change Source (Setup)</button>
          </div>
          <div class="settings">
            <div class="setting-row">
              <div>
                <div class="st-title">BirdNET-Go / BirdNET-Pi / BirdWeather</div>
                <div class="st-sub"><code>{data.birdnet_url || 'Not configured'}</code></div>
              </div>
              <span class="stream-state" style:color={data.birdnet_online ? 'var(--accent)' : 'var(--danger)'}>
                <span class="live-dot" style:background={data.birdnet_online ? '#4ade80' : '#f87171'}></span>
                {data.birdnet_online ? 'Connected' : 'Offline'}
              </span>
            </div>
            {#if data.settings.go2rtc_url}
              <div class="setting-row">
                <div>
                  <div class="st-title">go2rtc Streams</div>
                  <div class="st-sub"><code>{data.settings.go2rtc_url}</code></div>
                </div>
                <span class="st-sub">{activeStreamCount}/{data.streams.length} live</span>
              </div>
            {/if}
          </div>
        </div>

        <div class="card">
          <div class="panel-hdr">
            <h2>Frigate NVR</h2>
            <span>{frigateUrl.trim() ? 'Configured' : 'Optional'}</span>
          </div>
          <div class="settings">
            <div class="setting-row col-row">
              <div>
                <div class="st-title">Feeder Camera Bird Events</div>
                <div class="st-sub">Polls Frigate <code>label=bird</code> events and proxies real feeder camera snapshots</div>
              </div>
              <div class="wp-group">
                <input class="wp-input" type="url" placeholder="http://frigate.lan:5000" bind:value={frigateUrl} />
                <input class="wp-input" type="text" placeholder="Cameras (optional, e.g. feeder,deck)" bind:value={frigateCameras} />
              </div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="panel-hdr">
            <h2>Life-Bird &amp; Rare-Bird Alerts</h2>
            <span>6h cooldown</span>
          </div>
          <div class="settings">
            <div class="setting-row col-row">
              <div class="row-top">
                <div>
                  <div class="st-title">Outbound Webhook</div>
                  <div class="st-sub">Works with <code>ntfy.sh</code>, Discord webhooks, or Home Assistant webhooks</div>
                </div>
                <div class="seg">
                  <button class:active={alertLifeBird} onclick={() => (alertLifeBird = !alertLifeBird)}>Life Birds</button>
                  <button class:active={alertRareBird} onclick={() => (alertRareBird = !alertRareBird)}>Uncommon</button>
                </div>
              </div>
              <div class="wp-group">
                <input class="wp-input" type="url" placeholder="https://ntfy.sh/my-birds or Discord / HA webhook" bind:value={alertWebhookUrl} />
                <button class="action-btn" disabled={intBusy || !alertWebhookUrl.trim()} onclick={runTestAlert}>Test Alert</button>
              </div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="panel-hdr">
            <h2>Webhook Ingest &amp; Smart Home</h2>
            <span>API Endpoints</span>
          </div>
          <div class="settings">
            <div class="setting-row col-row">
              <div>
                <div class="st-title">Generic Sighting Ingest</div>
                <div class="st-sub">POST JSON sightings from Home Assistant, Bird Buddy, or custom scripts to <code>{originUrl}/api/ingest</code></div>
              </div>
              <div class="wp-group">
                <input class="wp-input" type="text" placeholder="Optional Bearer token (leave blank for LAN-open)" bind:value={ingestToken} />
              </div>
            </div>

            <div class="endpoint-list">
              <div class="ep-row">
                <span class="ep-lbl">Home Assistant Sensor</span>
                <code>{originUrl}/api/summary</code>
              </div>
              <div class="ep-row">
                <span class="ep-lbl">E-Ink / TRMNL Snapshot</span>
                <code>{originUrl}/api/render.png?w=800&amp;h=480&amp;theme=paper</code>
              </div>
              <div class="ep-row">
                <span class="ep-lbl">eBird CSV Export</span>
                <code>{originUrl}/api/export/ebird.csv?range=7d</code>
              </div>
            </div>

            <div class="save-bar">
              <div>
                {#if intMsg}<span class="cmd-ok">{intMsg}</span>{/if}
                {#if intErr}<span class="cmd-err">{intErr}</span>{/if}
              </div>
              <button class="action-btn primary" disabled={intBusy} onclick={saveIntegrations}>
                {intSaved ? 'Saved ✓' : 'Save Integrations'}
              </button>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="panel-hdr">
            <h2>Access Control &amp; Security</h2>
            <span>{data.has_pin ? 'PIN Protected' : 'LAN Open'}</span>
          </div>
          <div class="settings">
            <div class="setting-row col-row">
              <div>
                <div class="st-title">Admin Passcode</div>
                <div class="st-sub">
                  {data.env_managed_pin
                    ? 'Managed via PERCHFRAME_ADMIN_PIN environment variable.'
                    : 'Optional. Protects Yard settings, frame controls, and Verify/Dismiss actions. Display views and paired frames stay open.'}
                </div>
              </div>
              {#if !data.env_managed_pin}
                <div class="wp-group">
                  <input
                    class="wp-input"
                    type="password"
                    placeholder={data.has_pin ? 'New passcode (4+ chars)' : 'Set passcode (4+ chars)'}
                    bind:value={newPinInput}
                    onkeydown={(e) => e.key === 'Enter' && newPinInput.trim().length >= 4 && handleSavePIN(newPinInput.trim())}
                  />
                  <button
                    class="action-btn primary"
                    disabled={pinBusy || newPinInput.trim().length < 4}
                    onclick={() => handleSavePIN(newPinInput.trim())}
                  >
                    {data.has_pin ? 'Update PIN' : 'Enable PIN'}
                  </button>
                  {#if data.has_pin}
                    <button class="action-btn danger" disabled={pinBusy} onclick={() => handleSavePIN('')}>Remove</button>
                  {/if}
                </div>
              {/if}
              {#if pinMsg}<div class="cmd-ok">{pinMsg}</div>{/if}
              {#if pinErr}<div class="cmd-err">{pinErr}</div>{/if}
            </div>
          </div>
        </div>
      </div>
    {/if}
  </div>
  {/if}
</section>

<style>
  .yard {
    position: absolute;
    inset: 0;
    padding: 20px 24px 96px;
    background: var(--bg);
    overflow-y: auto;
  }

  .yard-shell {
    max-width: 1080px;
    margin: 0 auto;
    display: flex;
    flex-direction: column;
    gap: 18px;
  }

  .yard-hdr {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    flex-wrap: wrap;
    padding-bottom: 6px;
    border-bottom: 1px solid var(--border);
  }

  .yard-title h1 {
    margin: 0;
    font-family: var(--font-serif);
    font-size: 26px;
    font-weight: 700;
    line-height: 1.15;
    color: var(--text);
  }

  .yard-status {
    margin-top: 4px;
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--muted);
  }

  .yard-status .sep {
    opacity: 0.5;
  }

  .yard-tabs {
    display: inline-flex;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 12px;
    padding: 4px;
    gap: 4px;
  }

  .yard-tabs button {
    border: 0;
    background: transparent;
    color: var(--muted);
    font-size: 13px;
    font-weight: 600;
    padding: 7px 16px;
    border-radius: 9px;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    transition: background 0.15s ease, color 0.15s ease;
  }

  .yard-tabs button:hover {
    color: var(--text);
  }

  .yard-tabs button.active {
    background: var(--accent);
    color: #fff;
  }

  .tab-count {
    font-size: 11px;
    padding: 1px 6px;
    border-radius: 999px;
    background: rgba(255, 255, 255, 0.16);
  }

  .yard-tabs button:not(.active) .tab-count {
    background: var(--surface-2);
    color: var(--muted);
  }

  .overview-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
    gap: 18px;
    align-items: start;
  }

  .single-col {
    max-width: 820px;
    width: 100%;
    margin: 0 auto;
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .col {
    display: flex;
    flex-direction: column;
    gap: 16px;
    min-width: 0;
  }

  .kpis.kpis-4 {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }

  .endpoint-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px 12px;
    border-radius: 10px;
    background: var(--surface-2);
    border: 1px solid var(--border);
  }

  .ep-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
    font-size: 12px;
  }

  .ep-lbl {
    color: var(--muted);
    font-weight: 600;
  }

  .ep-row code {
    font-size: 11px;
    color: var(--text);
    background: var(--surface);
    padding: 3px 8px;
    border-radius: 6px;
    border: 1px solid var(--border);
    word-break: break-all;
  }

  .save-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding-top: 4px;
  }

  .brt-box {
    margin-top: 6px;
    padding-top: 12px;
    border-top: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .brt-hdr {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .brt-slider {
    width: 100%;
    accent-color: var(--accent);
    cursor: pointer;
  }

  .brt-presets {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 8px;
  }

  .sun-offsets {
    display: flex;
    align-items: center;
    gap: 14px;
    flex-wrap: wrap;
  }

  .off-item {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-size: 12px;
    font-weight: 600;
    color: var(--muted);
  }

  .lock-gate {
    min-height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 24px;
  }

  .lock-card {
    max-width: 440px;
    width: 100%;
  }

  .lock-card .kicker {
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.14em;
    color: var(--accent);
    font-weight: 700;
  }

  .lock-card h2 {
    margin: 2px 0 4px;
    font-family: var(--font-serif);
    font-size: 24px;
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

  @media (max-width: 900px) {
    .yard {
      padding: 14px 14px 92px;
    }

    .overview-grid {
      grid-template-columns: 1fr;
    }

    .kpis.kpis-4 {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .yard-tabs {
      width: 100%;
      justify-content: space-between;
    }

    .yard-tabs button {
      flex: 1;
      justify-content: center;
      padding: 8px 10px;
    }
  }

  .card {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 20px;
    padding: 16px 18px;
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-width: 0;
  }

  .panel-hdr {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 10px;
    padding-bottom: 10px;
    border-bottom: 1px solid var(--border);
  }

  .panel-hdr h2 {
    margin: 0;
    font-size: 12px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--accent);
  }

  .panel-hdr span {
    font-size: 13px;
    color: var(--muted);
    font-weight: 600;
  }

  .hdr-actions {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  .kpis {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
  }

  .kpi {
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 14px;
    padding: 12px;
  }

  .num {
    font-family: var(--serif);
    font-size: 30px;
    font-weight: 700;
    line-height: 1;
    color: var(--accent);
  }

  .lbl {
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--muted);
    font-weight: 700;
    margin-top: 5px;
  }

  .sub-hdr {
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--muted);
  }

  .chart {
    min-height: 100px;
    display: flex;
    align-items: flex-end;
    gap: 5px;
    padding-top: 6px;
  }

  .bar-col {
    flex: 1;
    height: 100px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: flex-end;
    gap: 4px;
  }

  .bar {
    width: 100%;
    min-height: 4px;
    border-radius: 5px 5px 2px 2px;
    background: linear-gradient(180deg, var(--accent), rgba(74, 222, 128, 0.25));
  }

  .bar-lbl {
    font-size: 11px;
    color: var(--muted);
    font-weight: 600;
    height: 13px;
  }

  .streams {
    display: flex;
    flex-direction: column;
    gap: 7px;
  }

  .stream-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 9px 12px;
    border-radius: 12px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    font-size: 13px;
    font-weight: 600;
  }

  .stream-state {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    font-size: 12px;
  }

  .empty-note {
    font-size: 13px;
    color: var(--muted);
    padding: 4px 0;
  }

  .status-msg {
    font-size: 13px;
    font-weight: 600;
    color: var(--accent);
  }

  .status-msg.err {
    color: var(--danger);
  }

  .remote-grid {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .add-row {
    display: flex;
    gap: 8px;
  }

  .add-row input {
    flex: 1;
    min-width: 0;
    padding: 8px 12px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 13px;
  }

  .frame-tabs {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .frame-chip {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    min-height: 40px;
    padding: 7px 13px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
  }

  .frame-chip.active {
    border-color: var(--accent);
    background: rgba(74, 222, 128, 0.14);
  }

  .dot-sm {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--muted);
    opacity: 0.45;
  }

  .dot-sm.on {
    background: #4ade80;
    opacity: 1;
  }

  .this-tag {
    font-size: 10px;
    padding: 1px 6px;
    border-radius: 999px;
    background: var(--accent);
    color: var(--accent-ink);
    text-transform: uppercase;
  }

  .settings {
    display: flex;
    flex-direction: column;
  }

  .setting-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: wrap;
    gap: 10px;
    padding: 10px 0;
    border-bottom: 1px solid var(--border);
  }

  .setting-row:last-child {
    border-bottom: none;
    padding-bottom: 0;
  }

  .st-title {
    font-weight: 700;
    font-size: 14px;
  }

  .st-sub {
    font-size: 12px;
    color: var(--muted);
    margin-top: 2px;
  }

  .ctrl-group {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }

  .hour-sel {
    min-height: 38px;
    padding: 5px 10px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
  }

  .to-lbl {
    font-size: 12px;
    color: var(--muted);
  }

  .adv-toggle {
    width: 100%;
    min-height: 44px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 10px;
    padding: 10px 14px;
    border-radius: 12px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
    text-align: left;
  }

  .setting-row.col-row {
    flex-direction: column;
    align-items: stretch;
  }

  .row-top {
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: wrap;
    gap: 10px;
  }

  .art-stack {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-top: 4px;
  }

  .art-row {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 10px 12px;
    border-radius: 14px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    transition: border-color 0.15s ease, opacity 0.15s ease, transform 0.14s ease;
  }

  .art-main {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    width: 100%;
  }

  .art-sub-opts {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    padding-top: 8px;
    padding-left: 26px;
    border-top: 1px solid var(--border);
  }

  .sub-opt-lbl {
    font-size: 12px;
    font-weight: 600;
    color: var(--muted);
  }

  .prop-chip {
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--muted);
    font-size: 12px;
    font-weight: 600;
    padding: 5px 11px;
    border-radius: 999px;
    cursor: pointer;
    transition: border-color 0.15s ease, background 0.15s ease, color 0.15s ease;
  }

  .prop-chip:hover {
    color: var(--text);
    border-color: var(--accent);
  }

  .prop-chip.active {
    background: rgba(74, 222, 128, 0.14);
    border-color: var(--accent);
    color: var(--accent);
  }

  .art-row[draggable='true'] {
    cursor: grab;
  }

  .art-row[draggable='true']:active {
    cursor: grabbing;
  }

  .art-row.is-primary {
    border-color: rgba(74, 222, 128, 0.55);
    background: rgba(74, 222, 128, 0.08);
  }

  .art-row.off {
    opacity: 0.52;
  }

  .art-row.dragging {
    opacity: 0.4;
  }

  .art-row.drag-over {
    border-color: var(--accent);
    transform: scale(1.01);
  }

  .art-left {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
  }

  .art-text {
    min-width: 0;
  }

  .art-title-line {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }

  .art-name {
    font-size: 14px;
    font-weight: 700;
  }

  .art-desc {
    font-size: 12px;
    color: var(--muted);
    margin-top: 2px;
  }

  .art-badge {
    font-size: 11px;
    font-weight: 700;
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--muted);
  }

  .art-badge.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--accent-ink);
  }

  .art-right {
    display: flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
  }

  .prio-grip {
    color: var(--muted);
    font-size: 14px;
    letter-spacing: -1px;
    opacity: 0.65;
  }

  .prio-mv {
    min-width: 32px;
    min-height: 32px;
    border: none;
    background: transparent;
    color: var(--muted);
    font-size: 11px;
    cursor: pointer;
    border-radius: 8px;
  }

  .prio-mv:hover:not(:disabled) {
    color: var(--text);
    background: rgba(255, 255, 255, 0.08);
  }

  .prio-mv:disabled {
    opacity: 0.22;
    cursor: default;
  }

  .switch {
    position: relative;
    width: 44px;
    height: 26px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: var(--surface);
    padding: 0;
    cursor: pointer;
    margin-left: 6px;
    transition: background 0.18s ease, border-color 0.18s ease;
  }

  .switch.on {
    background: var(--accent);
    border-color: var(--accent);
  }

  .switch:disabled {
    opacity: 0.55;
    cursor: default;
  }

  .switch-knob {
    position: absolute;
    top: 2px;
    left: 2px;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 1px 4px rgba(0, 0, 0, 0.35);
    transition: transform 0.18s ease;
  }

  .switch.on .switch-knob {
    transform: translateX(18px);
  }

  .qr-pair {
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 12px 0;
    border-bottom: 1px solid var(--border);
    flex-wrap: wrap;
  }

  .qr-pair.top-qr {
    border-bottom: none;
    padding: 4px 0 0;
  }

  .url-lbl {
    font-size: 12px;
    font-weight: 700;
    color: var(--muted);
    flex-shrink: 0;
  }

  .qr-img {
    width: 92px;
    height: 92px;
    border-radius: 12px;
    background: #fff;
    padding: 4px;
    flex-shrink: 0;
  }

  .qr-meta {
    flex: 1;
    min-width: 200px;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .url-strip {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 4px 6px 4px 10px;
    border-radius: 11px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    min-width: 0;
  }

  .url-input {
    flex: 1;
    min-width: 0;
    background: transparent;
    border: none;
    color: var(--accent);
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 12px;
    font-weight: 700;
    user-select: text;
    -webkit-user-select: text;
    cursor: text;
  }

  .copy-btn {
    flex-shrink: 0;
    padding: 6px 12px;
    font-size: 12px;
  }

  .wp-group {
    display: flex;
    align-items: center;
    gap: 6px;
    flex: 1;
    max-width: 310px;
    min-width: 200px;
  }

  .wp-input {
    flex: 1;
    min-width: 0;
    min-height: 38px;
    padding: 6px 10px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 12px;
    user-select: text;
    -webkit-user-select: text;
  }

  .danger-zone {
    margin-top: 12px;
    padding: 12px 14px;
    border-radius: 14px;
    border: 1px solid rgba(248, 113, 113, 0.35);
    background: rgba(248, 113, 113, 0.08);
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  .action-btn.danger.armed {
    background: #dc2626;
    border-color: #dc2626;
    color: #fff;
  }
</style>
