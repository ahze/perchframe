<script lang="ts">
  import { onDestroy } from 'svelte';
  import type { CritterMode, Detection, FrameProfile, MediaStyle, PropsMode, SpeciesFacts, SpeciesSummary, WeatherInfo } from '../types';
  import { detectionAction, fetchSpeciesFacts, sendFrameCommand, unlockAdmin } from '../api';
  import { photoUrlForStyle } from '../sky';
  import PaperBird from './PaperBird.svelte';

  interface Props {
    species: SpeciesSummary | null;
    detections: Detection[];
    hasPin: boolean;
    adminUnlocked?: boolean;
    hasAudio?: boolean;
    mediaStyle?: MediaStyle;
    propsMode?: PropsMode;
    critterMode?: CritterMode;
    weather?: WeatherInfo;
    localHour?: number;
    frames?: FrameProfile[];
    currentFrameId?: string;
    playingUrl: string;
    isPlaying: boolean;
    audioProgress?: number;
    onPlay: (url: string) => void;
    onClose: () => void;
    onMutated: () => void;
    onIgnoreSpecies?: (commonName: string) => Promise<void>;
  }

  let {
    species,
    detections,
    hasPin,
    adminUnlocked = false,
    hasAudio = true,
    mediaStyle = 'photo',
    propsMode = 'fun',
    critterMode = 'badge',
    weather,
    localHour,
    frames = [],
    currentFrameId = 'default',
    playingUrl,
    isPlaying,
    audioProgress = 0,
    onPlay,
    onClose,
    onMutated,
    onIgnoreSpecies
  }: Props = $props();

  let busyId = $state<number | null>(null);
  let feedback = $state('');
  let feedbackError = $state(false);
  let feedbackTimer: ReturnType<typeof setTimeout> | null = null;
  let pinInput = $state('');
  let showPinForm = $state(false);
  let pinUnlocking = $state(false);
  let pinError = $state('');
  let localUnlocked = $state(false);
  let pendingAction = $state<{ det: Detection; action: 'verify' | 'dismiss' } | null>(null);
  let pinFieldEl = $state<HTMLInputElement | null>(null);
  let isUnlocked = $derived(adminUnlocked || localUnlocked);

  $effect(() => {
    localUnlocked = adminUnlocked;
  });
  let localVerdicts = $state<Record<number, string>>({});
  let pushLabel = $state('');
  let pushTimer: ReturnType<typeof setTimeout> | null = null;
  let ignoreConfirm = $state(false);
  let ignoreBusy = $state(false);
  let shareBusy = $state(false);
  let facts = $state<SpeciesFacts | null>(null);

  let otherFrames = $derived(frames.filter((f) => f.id !== currentFrameId && f.device_type !== 'eink'));
  let targetFrame = $derived(
    otherFrames.find((f) => f.online) ?? otherFrames[0] ?? null
  );

  async function sharePostcard() {
    if (!species || shareBusy) return;
    shareBusy = true;
    try {
      const canvas = document.createElement('canvas');
      canvas.width = 1080;
      canvas.height = 1350;
      const ctx = canvas.getContext('2d');
      if (!ctx) return;

      // Archival Museum Paper backdrop & double mat frame
      ctx.fillStyle = '#F4EFE4';
      ctx.fillRect(0, 0, canvas.width, canvas.height);
      ctx.strokeStyle = '#C9BFA9';
      ctx.lineWidth = 4;
      ctx.strokeRect(42, 42, canvas.width - 84, canvas.height - 84);
      ctx.strokeStyle = 'rgba(27, 38, 31, 0.18)';
      ctx.lineWidth = 1.5;
      ctx.strokeRect(58, 58, canvas.width - 116, canvas.height - 116);

      // Header stamp
      ctx.fillStyle = '#5D6B62';
      ctx.font = '700 22px system-ui, sans-serif';
      ctx.textAlign = 'center';
      const todayLabel = new Date().toLocaleDateString([], { month: 'long', day: 'numeric', year: 'numeric' }).toUpperCase();
      ctx.fillText(`BACKYARD VISITOR · ${todayLabel}`, canvas.width / 2, 118);

      // Bird image
      const artUrl = photoUrlForStyle(species.photo_url, mediaStyle);
      await new Promise<void>((resolve) => {
        const img = new Image();
        img.crossOrigin = 'anonymous';
        img.onload = () => {
          const maxW = 780;
          const maxH = 720;
          const iw = img.naturalWidth || img.width || 512;
          const ih = img.naturalHeight || img.height || 512;
          const ratio = Math.min(maxW / iw, maxH / ih);
          const w = iw * ratio;
          const h = ih * ratio;
          ctx.drawImage(img, (canvas.width - w) / 2, 165 + (maxH - h) / 2, w, h);
          resolve();
        };
        img.onerror = () => resolve();
        img.src = artUrl;
      });

      // Species typography
      ctx.fillStyle = '#1B261F';
      ctx.font = '700 66px Georgia, serif';
      ctx.fillText(species.common_name, canvas.width / 2, 990);
      ctx.fillStyle = '#5D6B62';
      ctx.font = 'italic 34px Georgia, serif';
      ctx.fillText(species.scientific_name || '', canvas.width / 2, 1044);

      // Stats pill line
      ctx.fillStyle = '#1F6B48';
      ctx.font = '700 28px system-ui, sans-serif';
      const visitText = `${species.count} ${species.count === 1 ? 'visit' : 'visits'} recorded`;
      ctx.fillText(visitText, canvas.width / 2, 1120);

      if (facts?.note) {
        ctx.fillStyle = '#4B5950';
        ctx.font = '400 24px Georgia, serif';
        const note = facts.note.length > 86 ? facts.note.slice(0, 83) + '...' : facts.note;
        ctx.fillText(note, canvas.width / 2, 1185);
      }

      ctx.fillStyle = '#8B948D';
      ctx.font = '700 20px system-ui, sans-serif';
      ctx.fillText('PERCHFRAME', canvas.width / 2, 1264);

      const blob: Blob | null = await new Promise((res) => canvas.toBlob(res, 'image/png'));
      if (!blob) return;
      const slug = species.common_name.toLowerCase().replace(/[^a-z0-9]+/g, '-');
      const file = new File([blob], `perchframe-${slug}.png`, { type: 'image/png' });
      if (navigator.canShare && navigator.canShare({ files: [file] })) {
        await navigator.share({ title: species.common_name, text: `Heard ${species.common_name} in the backyard!`, files: [file] });
      } else {
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `perchframe-${slug}.png`;
        a.click();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
        setStatus('Postcard saved!', false);
      }
    } catch {
      // User cancelled share sheet or canvas failed
    } finally {
      shareBusy = false;
    }
  }

  let lastSpeciesKey = '';
  $effect(() => {
    const key = species?.common_name ?? '';
    if (key !== lastSpeciesKey) {
      lastSpeciesKey = key;
      localVerdicts = {};
      pinInput = '';
      showPinForm = false;
      pinUnlocking = false;
      pinError = '';
      pendingAction = null;
      feedback = '';
      feedbackError = false;
      pushLabel = '';
      ignoreConfirm = false;
      ignoreBusy = false;
      if (feedbackTimer) {
        clearTimeout(feedbackTimer);
        feedbackTimer = null;
      }
    }
  });

  $effect(() => {
    if (!species) {
      facts = null;
      return;
    }
    const name = species.common_name;
    const sci = species.scientific_name || '';
    let cancelled = false;
    void fetchSpeciesFacts(name, sci).then((res) => {
      if (!cancelled) facts = res;
    });
    return () => {
      cancelled = true;
    };
  });

  onDestroy(() => {
    if (feedbackTimer) clearTimeout(feedbackTimer);
    if (pushTimer) clearTimeout(pushTimer);
  });

  async function showOnFrame(frameId: string) {
    if (!species || !frameId) return;
    try {
      if (frameId === '__all__') {
        const targets = otherFrames.filter((f) => f.online);
        const list = targets.length > 0 ? targets : otherFrames;
        await Promise.all(list.map((f) => sendFrameCommand(f.id, 'show_bird', undefined, species!.common_name)));
        pushLabel = `Sent to ${list.length} frames ✓`;
      } else {
        const tf = otherFrames.find((f) => f.id === frameId);
        await sendFrameCommand(frameId, 'show_bird', undefined, species.common_name);
        pushLabel = `Sent to ${tf?.name ?? frameId} ✓`;
      }
      if (pushTimer) clearTimeout(pushTimer);
      pushTimer = setTimeout(() => (pushLabel = ''), 2400);
    } catch {
      setStatus('Failed to send to frame', true);
    }
  }

  function handleWindowKey(e: KeyboardEvent) {
    if (species && e.key === 'Escape') {
      onClose();
    }
  }

  let clips = $derived(
    species ? detections.filter((d) => d.common_name.toLowerCase() === species.common_name.toLowerCase()).slice(0, 14) : []
  );

  interface ClipGroup {
    date: string;
    label: string;
    items: Detection[];
  }

  function formatDateHeading(isoDate: string): string {
    if (!isoDate) return 'Recent';
    const now = new Date();
    const todayIso = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`;
    const yest = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1);
    const yestIso = `${yest.getFullYear()}-${String(yest.getMonth() + 1).padStart(2, '0')}-${String(yest.getDate()).padStart(2, '0')}`;
    const [y, m, d] = isoDate.split('-').map(Number);
    const dtObj = y && m && d ? new Date(y, m - 1, d) : null;
    const shortStr = dtObj ? dtObj.toLocaleDateString('en-US', { month: 'short', day: 'numeric' }) : isoDate;
    if (isoDate === todayIso) return `Today · ${shortStr}`;
    if (isoDate === yestIso) return `Yesterday · ${shortStr}`;
    return dtObj ? dtObj.toLocaleDateString('en-US', { weekday: 'short', month: 'short', day: 'numeric' }) : isoDate;
  }

  let clipGroups = $derived.by<ClipGroup[]>(() => {
    const groups: ClipGroup[] = [];
    for (const clip of clips) {
      const key = clip.date || 'unknown';
      const last = groups[groups.length - 1];
      if (last && last.date === key) {
        last.items.push(clip);
      } else {
        groups.push({ date: key, label: formatDateHeading(clip.date), items: [clip] });
      }
    }
    return groups;
  });

  function effectiveVerdict(clip: Detection): string {
    return localVerdicts[clip.id] ?? clip.verified ?? '';
  }

  function setStatus(msg: string, isError = false, durationMs = 2800) {
    feedback = msg;
    feedbackError = isError;
    if (feedbackTimer) clearTimeout(feedbackTimer);
    if (msg) {
      feedbackTimer = setTimeout(() => {
        feedback = '';
        feedbackError = false;
      }, durationMs);
    }
  }

  function openPinPrompt(queued: { det: Detection; action: 'verify' | 'dismiss' } | null) {
    pendingAction = queued;
    pinError = '';
    showPinForm = true;
    queueMicrotask(() => {
      pinFieldEl?.scrollIntoView({ block: 'nearest' });
      pinFieldEl?.focus();
    });
  }

  function cancelPinPrompt() {
    showPinForm = false;
    pendingAction = null;
    pinInput = '';
    pinError = '';
  }

  async function submitPinUnlock() {
    const code = pinInput.trim();
    if (!code || pinUnlocking) return;
    pinUnlocking = true;
    pinError = '';
    try {
      await unlockAdmin(code);
      localUnlocked = true;
      showPinForm = false;
      pinInput = '';
      const queued = pendingAction;
      pendingAction = null;
      if (queued) {
        await executeDetectionAction(queued.det, queued.action, code, true);
      } else {
        setStatus('✓ Unlocked for 30 days', false, 4000);
        onMutated();
      }
    } catch (e) {
      pinError = e instanceof Error ? e.message : 'Incorrect passcode';
      queueMicrotask(() => {
        pinFieldEl?.focus();
        pinFieldEl?.select();
      });
    } finally {
      pinUnlocking = false;
    }
  }

  async function executeDetectionAction(
    det: Detection,
    action: 'verify' | 'dismiss',
    explicitPin?: string,
    justUnlocked = false
  ) {
    if (busyId !== null) return;
    const prev = effectiveVerdict(det);
    const next = action === 'verify' ? 'correct' : 'false_positive';
    const doneMsg = justUnlocked
      ? action === 'verify'
        ? '✓ Unlocked · Confirmed'
        : '✓ Unlocked · Marked false positive'
      : action === 'verify'
        ? 'Confirmed'
        : 'Marked false positive';
    busyId = det.id;
    localVerdicts = { ...localVerdicts, [det.id]: next };
    setStatus(doneMsg, false, justUnlocked ? 4000 : 2800);
    try {
      await detectionAction(det.id, action, explicitPin);
      onMutated();
    } catch (e) {
      localVerdicts = { ...localVerdicts, [det.id]: prev };
      const msg = e instanceof Error ? e.message : 'Action failed';
      if (hasPin && /passcode|pin|unauthorized|401|403/i.test(msg)) {
        localUnlocked = false;
        feedback = '';
        openPinPrompt({ det, action });
        pinError = msg;
        return;
      }
      setStatus(msg, true);
    } finally {
      busyId = null;
    }
  }

  async function runAction(det: Detection, action: 'verify' | 'dismiss') {
    if (busyId !== null) return;
    if (hasPin && !isUnlocked) {
      openPinPrompt({ det, action });
      return;
    }
    await executeDetectionAction(det, action);
  }
</script>

<svelte:window onkeydown={handleWindowKey} />

{#if species}
  <div class="backdrop" role="presentation" onclick={(e) => e.target === e.currentTarget && onClose()}>
    <div class="card" role="dialog" aria-modal="true" aria-labelledby="species-modal-title">
      <div class="media-pane" class:paper={mediaStyle === 'paperbirb'} class:plate={mediaStyle === 'illustrated' || mediaStyle === 'classic'}>
        {#if mediaStyle === 'paperbirb'}
          <div class="paper-pad">
            <PaperBird
              src={photoUrlForStyle(species.photo_url, 'paperbirb')}
              alt={species.common_name}
              speciesName={species.common_name}
              {propsMode}
              {weather}
              {localHour}
            />
          </div>
        {:else}
          <img
            class="photo"
            class:contain={mediaStyle === 'illustrated' || mediaStyle === 'classic'}
            src={photoUrlForStyle(species.photo_url, mediaStyle)}
            alt={species.common_name}
          />
        {/if}
      </div>
      <div class="right">
        <div class="top-row">
          <div>
            <h2 id="species-modal-title">{species.common_name}</h2>
            <div class="sci">{species.scientific_name}</div>
          </div>
          <button class="close" onclick={onClose} aria-label="Close">✕</button>
        </div>

        <div class="badges">
          {#if species.is_life_bird}
            <span class="meta-tag gold">★ New Life Bird!</span>
          {:else if species.is_rare}
            <span class="meta-tag rare">✦ Uncommon Visitor</span>
          {/if}
          {#if species.is_critter && critterMode !== 'show'}
            <span class="meta-tag critter">✦ Yard Critter</span>
          {/if}
          <span class="meta-tag emerald">{species.count} {species.count === 1 ? 'visit' : 'visits'}</span>
          <span class="meta-tag surface">Peak {species.max_confidence}%</span>
          {#if hasAudio && species.audio_url}
            <button
              type="button"
              class="action-btn primary push-frame-btn"
              onclick={() => species.audio_url && onPlay(species.audio_url)}
            >
              {playingUrl === species.audio_url && isPlaying ? '❚❚ Playing…' : '▶ Play Call'}
            </button>
          {/if}
          <button type="button" class="action-btn push-frame-btn" disabled={shareBusy} onclick={sharePostcard}>
            {shareBusy ? 'Creating...' : '✉ Share Postcard'}
          </button>
          {#if otherFrames.length === 1 && targetFrame}
            <button type="button" class="action-btn push-frame-btn" onclick={() => showOnFrame(targetFrame.id)}>
              {pushLabel || `Show on ${targetFrame.name}`}
            </button>
          {:else if otherFrames.length > 1}
            <select
              class="push-frame-sel"
              aria-label="Show this bird on another frame"
              value=""
              onchange={(e) => {
                const sel = e.currentTarget as HTMLSelectElement;
                if (sel.value) void showOnFrame(sel.value);
                sel.value = '';
              }}
            >
              <option value="">{pushLabel || 'Show on frame...'}</option>
              <option value="__all__">All Live Frames</option>
              {#each otherFrames as f (f.id)}
                <option value={f.id}>{f.online ? '● ' : '○ '}{f.name}</option>
              {/each}
            </select>
          {/if}
          {#if onIgnoreSpecies}
            <button
              type="button"
              class="action-btn hide-species-btn"
              class:confirm={ignoreConfirm}
              disabled={ignoreBusy}
              title="Hide this species from all views, life list, and alerts (reversible in Yard -> Integrations)"
              onclick={async () => {
                if (!species) return;
                if (!ignoreConfirm) {
                  ignoreConfirm = true;
                  return;
                }
                ignoreBusy = true;
                try {
                  await onIgnoreSpecies(species.common_name);
                  onClose();
                } catch {
                  setStatus('Failed to hide species', true);
                  ignoreConfirm = false;
                } finally {
                  ignoreBusy = false;
                }
              }}
            >
              {ignoreBusy ? 'Hiding…' : ignoreConfirm ? 'Confirm Hide?' : 'Hide Species'}
            </button>
          {/if}
        </div>

        {#if species.blurb}
          <p class="blurb">{species.blurb}</p>
        {/if}

        {#if facts && (facts.habitat || facts.diet || facts.size || facts.song)}
          <div class="modal-facts">
            {#if facts.habitat}
              <div class="mf-item"><span>Habitat</span><strong>{facts.habitat}</strong></div>
            {/if}
            {#if facts.diet}
              <div class="mf-item"><span>Diet</span><strong>{facts.diet}</strong></div>
            {/if}
            {#if facts.size}
              <div class="mf-item"><span>Size</span><strong>{facts.size}</strong></div>
            {/if}
            {#if facts.season}
              <div class="mf-item"><span>Season</span><strong>{facts.season}</strong></div>
            {/if}
            {#if facts.song}
              <div class="mf-item mf-wide"><span>Song &amp; Call</span><strong>{facts.song}</strong></div>
            {/if}
          </div>
        {/if}

        {#if hasPin && showPinForm}
          <form
            class="pin-card"
            onsubmit={(e) => {
              e.preventDefault();
              void submitPinUnlock();
            }}
          >
            <label class="pin-title" for="pinField">
              {#if pendingAction?.action === 'verify'}
                Enter caretaker passcode to confirm this call
              {:else if pendingAction?.action === 'dismiss'}
                Enter caretaker passcode to mark false positive
              {:else}
                Enter caretaker passcode to unlock for 30 days
              {/if}
            </label>
            <div class="pin-controls">
              <input
                id="pinField"
                bind:this={pinFieldEl}
                type="password"
                inputmode="numeric"
                pattern="[0-9]*"
                maxlength="12"
                enterkeyhint="go"
                autocomplete="one-time-code"
                value={pinInput}
                oninput={(e) => {
                  pinInput = e.currentTarget.value.replace(/\D+/g, '');
                }}
                placeholder="Enter PIN"
                disabled={pinUnlocking}
              />
              <button
                type="submit"
                class="action-btn primary"
                disabled={pinUnlocking || !pinInput.trim()}
              >
                {#if pinUnlocking}
                  Unlocking…
                {:else if pendingAction?.action === 'verify'}
                  Unlock &amp; Confirm
                {:else if pendingAction?.action === 'dismiss'}
                  Unlock &amp; Dismiss
                {:else}
                  Unlock
                {/if}
              </button>
              <button type="button" class="action-btn" disabled={pinUnlocking} onclick={cancelPinPrompt}>
                Cancel
              </button>
            </div>
            {#if pinError}
              <div class="pin-err">{pinError}</div>
            {/if}
          </form>
        {/if}

        <div class="clips-hdr-row">
          <div class="clips-hdr">{hasAudio ? 'Recorded Calls' : 'Recent Detections'}</div>
          {#if feedback}
            <div class="feedback" class:error={feedbackError}>{feedback}</div>
          {:else if hasPin && !isUnlocked && !showPinForm}
            <button type="button" class="unlock-pill" onclick={() => openPinPrompt(null)}>
              Unlock to verify
            </button>
          {:else if hasPin && isUnlocked}
            <span class="unlocked-pill">✓ Caretaker unlocked</span>
          {/if}
        </div>
        <div class="clips">
          {#each clipGroups as group (group.date)}
            <div class="date-group">
              <div class="date-hdr">
                <span>{group.label}</span>
                <span class="date-cnt">{group.items.length}</span>
              </div>
              <div class="date-rows">
                {#each group.items as clip (clip.id)}
                  {@const verdict = effectiveVerdict(clip)}
                  <div class="clip-row">
                    {#if hasAudio}
                      <button
                        class="clip-play"
                        class:playing={playingUrl === clip.audio_url && isPlaying}
                        style={playingUrl === clip.audio_url && isPlaying ? `--clip-prog:${Math.round(audioProgress)}%` : undefined}
                        onclick={() => clip.audio_url && onPlay(clip.audio_url)}
                      >
                        <span>{playingUrl === clip.audio_url && isPlaying ? '❚❚' : '▶'}</span>
                        <strong>{clip.time}</strong>
                        <span class="clip-src">{clip.source} · {clip.confidence}%</span>
                      </button>
                    {:else}
                      <div class="clip-play muted-row">
                        <strong>{clip.time}</strong>
                        <span class="clip-src">{clip.source} · {clip.confidence}%</span>
                      </div>
                    {/if}
                    <div class="clip-actions">
                      <button
                        type="button"
                        class="mini ok"
                        class:active={verdict === 'correct' || verdict === 'confirmed'}
                        disabled={busyId === clip.id}
                        title="Confirm detection"
                        onclick={() => runAction(clip, 'verify')}
                      >
                        ✓
                      </button>
                      <button
                        type="button"
                        class="mini del"
                        class:active={verdict === 'false_positive'}
                        disabled={busyId === clip.id}
                        title="Mark false positive"
                        onclick={() => runAction(clip, 'dismiss')}
                      >
                        ✕
                      </button>
                    </div>
                  </div>
                {/each}
              </div>
            </div>
          {:else}
            <div class="empty">No recent clips in this range.</div>
          {/each}
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
  .backdrop {
    position: absolute;
    inset: 0;
    background: rgba(5, 8, 9, 0.78);
    backdrop-filter: blur(14px);
    z-index: 80;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 26px;
  }

  .card {
    width: 100%;
    max-width: 940px;
    height: min(670px, 88vh);
    max-height: 88vh;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 26px;
    overflow: hidden;
    display: grid;
    grid-template-columns: 1.02fr 1fr;
    grid-template-rows: minmax(0, 1fr);
    box-shadow: 0 30px 90px rgba(0, 0, 0, 0.65);
  }

  .media-pane {
    position: relative;
    width: 100%;
    height: 100%;
    min-height: 0;
    background: var(--surface-2);
    overflow: hidden;
  }

  .media-pane.paper {
    background: radial-gradient(circle at 50% 45%, #243832 0%, #121a18 80%);
  }

  :global(body.theme-paper) .media-pane.paper {
    background: radial-gradient(circle at 50% 45%, #f5f0e5 0%, #e4decb 80%);
  }

  .media-pane.plate {
    background: #f5efe2;
  }

  .paper-pad {
    position: absolute;
    inset: 20px;
  }

  .photo {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center 25%;
    display: block;
  }

  .photo.contain {
    inset: 12px;
    width: calc(100% - 24px);
    height: calc(100% - 24px);
    object-fit: contain;
    object-position: center;
  }

  .push-frame-btn,
  .push-frame-sel {
    padding: 5px 12px;
    font-size: 12px;
    font-weight: 700;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    cursor: pointer;
  }

  .hide-species-btn {
    padding: 5px 12px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: transparent;
    color: var(--text-muted);
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    transition: border-color 0.15s, color 0.15s, background 0.15s;
  }

  .hide-species-btn:hover,
  .hide-species-btn.confirm {
    border-color: rgba(248, 113, 113, 0.55);
    color: #f87171;
    background: rgba(248, 113, 113, 0.12);
  }

  .right {
    padding: 22px 24px;
    display: flex;
    flex-direction: column;
    gap: 11px;
    overflow-y: auto;
  }

  .top-row {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 10px;
  }

  h2 {
    margin: 0;
    font-family: var(--serif);
    font-size: 30px;
    line-height: 1.1;
  }

  .sci {
    font-family: var(--serif);
    font-style: italic;
    font-size: 16px;
    color: var(--muted);
    margin-top: 2px;
  }

  .close {
    width: 36px;
    height: 36px;
    border-radius: 50%;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 16px;
    cursor: pointer;
    flex-shrink: 0;
  }

  .badges {
    display: flex;
    flex-wrap: wrap;
    gap: 7px;
  }

  .blurb {
    margin: 2px 0;
    font-size: 14px;
    line-height: 1.52;
    color: var(--muted);
  }

  .pin-card {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 11px 12px;
    border-radius: 12px;
    border: 1px solid rgba(74, 222, 128, 0.38);
    background: var(--surface-2);
  }

  .pin-title {
    font-size: 12.5px;
    font-weight: 700;
    color: var(--text);
  }

  .pin-controls {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }

  .pin-controls input {
    flex: 1;
    min-width: 150px;
    min-height: 40px;
    padding: 7px 11px;
    border-radius: 9px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    font-size: 15px;
  }

  .pin-err {
    font-size: 12.5px;
    font-weight: 700;
    color: var(--danger);
  }

  .unlock-pill {
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--muted);
    border-radius: 999px;
    padding: 4px 11px;
    font-size: 11.5px;
    font-weight: 700;
    cursor: pointer;
    font-family: inherit;
  }

  .unlock-pill:hover {
    color: var(--text);
    border-color: var(--accent);
  }

  .unlocked-pill {
    font-size: 11.5px;
    font-weight: 700;
    color: var(--accent);
  }

  .clips-hdr-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    min-height: 20px;
    margin-top: 4px;
  }

  .feedback {
    font-size: 12px;
    font-weight: 700;
    color: var(--accent);
  }

  .feedback.error {
    color: var(--danger);
  }

  .clips-hdr {
    font-size: 11px;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--accent);
  }

  .clips {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .date-group {
    border: 1px solid var(--border);
    border-radius: 14px;
    background: var(--surface-2);
    overflow: hidden;
  }

  .date-hdr {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px 12px;
    font-size: 12px;
    font-weight: 700;
    color: var(--muted);
    border-bottom: 1px solid var(--border);
    background: rgba(128, 128, 128, 0.06);
  }

  .date-cnt {
    font-size: 11px;
    padding: 2px 7px;
    border-radius: 999px;
    background: var(--surface);
    border: 1px solid var(--border);
  }

  .date-rows {
    display: flex;
    flex-direction: column;
  }

  .clip-row {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 7px 10px;
    border-bottom: 1px solid var(--border);
  }

  .clip-row:last-child {
    border-bottom: none;
  }

  .clip-play {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 10px;
    border: none;
    background: transparent;
    color: var(--text);
    font-size: 14px;
    cursor: pointer;
    text-align: left;
  }

  .clip-play.muted-row {
    cursor: default;
  }

  .clip-src {
    color: var(--muted);
    font-size: 13px;
  }

  .clip-actions {
    display: flex;
    gap: 10px;
    flex-shrink: 0;
  }

  .mini {
    width: 44px;
    height: 44px;
    border-radius: 12px;
    border: 1px solid var(--border);
    font-weight: 800;
    cursor: pointer;
    font-size: 16px;
    transition: transform 0.1s ease, background 0.15s ease, color 0.15s ease;
  }

  .mini:active {
    transform: scale(0.9);
  }

  .mini.ok {
    background: rgba(74, 222, 128, 0.16);
    color: var(--accent);
    border-color: rgba(74, 222, 128, 0.45);
  }

  .mini.ok.active {
    background: var(--accent);
    color: var(--accent-ink);
    border-color: var(--accent);
  }

  .mini.del {
    background: rgba(248, 113, 113, 0.14);
    color: var(--danger);
    border-color: rgba(248, 113, 113, 0.45);
  }

  .mini.del.active {
    background: var(--danger);
    color: #fff;
    border-color: var(--danger);
  }

  .empty {
    font-size: 13px;
    color: var(--muted);
  }

  @media (max-width: 780px) {
    .backdrop {
      padding: 12px;
      align-items: flex-end;
    }

    .card {
      grid-template-columns: 1fr;
      grid-template-rows: auto;
      height: auto;
      max-height: 90vh;
      overflow-y: auto;
    }

    .media-pane {
      min-height: 0;
      height: 220px;
    }

    .right {
      padding: 16px;
      overflow-y: visible;
    }
  }

  .modal-facts {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
    margin-bottom: 14px;
  }

  .mf-item {
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 11px;
    padding: 7px 10px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .mf-item.mf-wide {
    grid-column: 1 / -1;
  }

  .mf-item span {
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--muted);
  }

  .mf-item strong {
    font-size: 12.5px;
    font-weight: 600;
    color: var(--text);
    line-height: 1.3;
  }

  .clip-play.playing {
    background: linear-gradient(
      90deg,
      rgba(74, 222, 128, 0.2) var(--clip-prog, 0%),
      transparent var(--clip-prog, 0%)
    );
    background: linear-gradient(
      90deg,
      color-mix(in srgb, var(--accent) 20%, transparent) var(--clip-prog, 0%),
      transparent var(--clip-prog, 0%)
    );
  }
</style>
