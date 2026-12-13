<script lang="ts">
  interface Props {
    active: boolean;
    clockText: string;
    dateText: string;
    lastBird: string;
    onWake: () => void;
  }

  let { active, clockText, dateText, lastBird, onWake }: Props = $props();
</script>

{#if active}
  <button class="night" onclick={onWake} aria-label="Wake screen">
    <div class="clock">{clockText}</div>
    <div class="date">{dateText}</div>
    <div class="note">Quiet hours · Last visitor: {lastBird} · Tap anywhere to wake</div>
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
  }

  .clock {
    font-size: clamp(64px, 16vw, 148px);
    font-weight: 200;
    letter-spacing: -0.04em;
    color: rgba(243, 241, 236, 0.42);
    line-height: 1;
  }

  .date {
    font-family: var(--serif);
    font-size: clamp(18px, 3.2vw, 24px);
    color: rgba(243, 241, 236, 0.28);
    margin-top: 12px;
  }

  .note {
    margin-top: 34px;
    padding: 0 20px;
    text-align: center;
    font-size: 14px;
    color: rgba(74, 222, 128, 0.36);
    letter-spacing: 0.04em;
  }
</style>
