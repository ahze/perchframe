<script lang="ts">
  interface Props {
    active: boolean;
    clockText: string;
    dateText: string;
    lastBird: string;
    onWake: () => void;
  }

  let { active, clockText, dateText, lastBird, onWake }: Props = $props();

  // Gentle 5-minute pixel shift (±10px X, ±8px Y) to prevent 24/7/365 panel retention/burn-in.
  let shiftBucket = $state(Math.floor(Date.now() / 300000));
  $effect(() => {
    if (!active) return;
    shiftBucket = Math.floor(Date.now() / 300000);
    const iv = setInterval(() => {
      shiftBucket = Math.floor(Date.now() / 300000);
    }, 60000);
    return () => clearInterval(iv);
  });
  const shiftOffsets: [number, number][] = [
    [0, 0],
    [8, -5],
    [-7, 6],
    [10, 5],
    [-9, -6],
    [4, 8]
  ];
  let curShift = $derived(shiftOffsets[shiftBucket % shiftOffsets.length]);

  const stars = [
    { x: 12, y: 16, r: 1.2, d: 0 },
    { x: 24, y: 28, r: 0.9, d: 1.4 },
    { x: 35, y: 12, r: 1.4, d: 2.8 },
    { x: 48, y: 22, r: 1.0, d: 0.6 },
    { x: 64, y: 14, r: 1.3, d: 2.1 },
    { x: 78, y: 24, r: 1.1, d: 3.3 },
    { x: 88, y: 15, r: 1.5, d: 1.1 },
    { x: 18, y: 74, r: 1.0, d: 2.4 },
    { x: 82, y: 70, r: 1.2, d: 0.9 },
    { x: 68, y: 80, r: 0.9, d: 1.8 },
    { x: 30, y: 82, r: 1.1, d: 3.0 }
  ];
</script>

{#if active}
  <button class="night" onclick={onWake} aria-label="Wake screen">
    <svg class="stars" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
      {#each stars as st}
        <circle cx={st.x} cy={st.y} r={st.r * 0.25} style={`animation-delay:${st.d}s`} />
      {/each}
    </svg>
    <div class="night-inner" style:transform={`translate(${curShift[0]}px, ${curShift[1]}px)`}>
      <div class="crescent" aria-hidden="true">☾</div>
      <div class="clock">{clockText}</div>
      <div class="date">{dateText}</div>
      <div class="note">
        Sleep well · {lastBird ? `Last visitor: ${lastBird}` : 'Listening for the dawn chorus'} · Tap anywhere to wake
      </div>
    </div>
  </button>
{/if}

<style>
  .night {
    position: absolute;
    inset: 0;
    z-index: 95;
    border: none;
    background: #030405;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    overflow: hidden;
  }

  .stars {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
  }

  .stars circle {
    fill: rgba(243, 240, 232, 0.22);
    animation: twinkle 6s ease-in-out infinite alternate;
  }

  @keyframes twinkle {
    from {
      opacity: 0.2;
    }
    to {
      opacity: 0.85;
    }
  }

  .night-inner {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    transition: transform 1.6s ease;
  }

  .crescent {
    font-size: 20px;
    color: rgba(230, 184, 79, 0.26);
    margin-bottom: 10px;
  }

  .clock {
    font-size: clamp(64px, 16vw, 148px);
    font-weight: 300;
    font-variant-numeric: tabular-nums;
    letter-spacing: -0.04em;
    color: rgba(243, 240, 232, 0.46);
    line-height: 1;
  }

  .date {
    font-family: var(--serif);
    font-size: clamp(18px, 3.2vw, 24px);
    color: rgba(243, 240, 232, 0.34);
    margin-top: 12px;
  }

  .note {
    margin-top: 34px;
    padding: 0 20px;
    text-align: center;
    font-size: 14px;
    color: rgba(134, 214, 170, 0.5);
    letter-spacing: 0.04em;
  }

  @media (prefers-reduced-motion: reduce) {
    .stars circle {
      animation: none;
    }
  }
</style>
