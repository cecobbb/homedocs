<script lang="ts">
  import { untrack } from 'svelte';
  import { Calendar } from '@lucide/svelte';
  import { formatISODateToDMY, parseUserDateInput } from '../dates';

  interface Props {
    id: string;
    name: string;
    value?: string;
    resetKey?: number;
    describedBy?: string;
    placeholder?: string;
    inputClass?: string;
    onchange?: (iso: string) => void;
    oninvalid?: () => void;
  }

  let {
    id,
    name,
    value = $bindable(''),
    resetKey = 0,
    describedBy = undefined,
    placeholder = 'DD.MM.YYYY',
    inputClass = 'bg-white dark:bg-slate-950',
    onchange,
    oninvalid,
  }: Props = $props();

  let draftText = $state(untrack(() => formatISODateToDMY(value)));
  let showError = $state(false);
  let lastSyncedISO = untrack(() => value);
  let prevResetKey = untrack(() => resetKey);

  let textEl: HTMLInputElement | undefined = $state();
  let pickerEl: HTMLInputElement | undefined = $state();

  const invalidMsg = 'Enter a valid date (DD.MM.YYYY or YYYY-MM-DD).';

  $effect(() => {
    const currentValue = value;
    const currentReset = resetKey;
    if (currentReset !== prevResetKey || currentValue !== lastSyncedISO) {
      prevResetKey = currentReset;
      lastSyncedISO = currentValue;
      draftText = formatISODateToDMY(currentValue);
      showError = false;
      textEl?.setCustomValidity('');
    }
  });

  const computedDescribedBy = $derived(
    [describedBy, showError ? `${id}-error` : undefined].filter(Boolean).join(' ') || undefined,
  );

  function handleTextInput() {
    const parsed = parseUserDateInput(draftText);
    if (parsed !== null) {
      showError = false;
      textEl?.setCustomValidity('');
      if (parsed !== lastSyncedISO) {
        lastSyncedISO = parsed;
        value = parsed;
        onchange?.(parsed);
      }
    } else {
      textEl?.setCustomValidity(invalidMsg);
    }
  }

  function handleTextBlur() {
    const parsed = parseUserDateInput(draftText);
    if (parsed === null) {
      showError = true;
      textEl?.setCustomValidity(invalidMsg);
      return;
    }

    showError = false;
    textEl?.setCustomValidity('');
    if (parsed !== lastSyncedISO) {
      lastSyncedISO = parsed;
      value = parsed;
      onchange?.(parsed);
    }
    draftText = parsed ? formatISODateToDMY(parsed) : '';
  }

  function handleTextInvalid() {
    showError = true;
    oninvalid?.();
  }

  function openCalendarPicker() {
    const el = pickerEl;
    if (!el) return;
    try {
      if (typeof el.showPicker === 'function') {
        el.showPicker();
        return;
      }
    } catch {
      // fall through to focus/click fallback
    }
    el.focus();
    el.click();
  }

  function handlePickerChange() {
    const iso = pickerEl?.value ?? '';
    lastSyncedISO = iso;
    value = iso;
    draftText = formatISODateToDMY(iso);
    showError = false;
    textEl?.setCustomValidity('');
    onchange?.(iso);
  }
</script>

<div class="relative mt-1.5 flex items-center">
  <input
    bind:this={textEl}
    {id}
    {name}
    type="text"
    inputmode="numeric"
    autocomplete="off"
    autocorrect="off"
    autocapitalize="none"
    spellcheck="false"
    enterkeyhint="next"
    {placeholder}
    aria-invalid={showError ? 'true' : undefined}
    aria-describedby={computedDescribedBy}
    bind:value={draftText}
    oninput={handleTextInput}
    onblur={handleTextBlur}
    oninvalid={handleTextInvalid}
    class="block w-full rounded-lg border px-3 py-2 pr-10 text-sm font-mono-code text-slate-900 placeholder:font-sans placeholder:text-slate-400 dark:text-slate-100 dark:placeholder:text-slate-500 {inputClass} {showError
      ? 'border-rose-500 focus:border-rose-500 dark:border-rose-400'
      : 'border-slate-200 dark:border-slate-700'}"
  />
  <input
    bind:this={pickerEl}
    type="date"
    value={value}
    tabindex="-1"
    aria-hidden="true"
    oninput={handlePickerChange}
    onchange={handlePickerChange}
    class="pointer-events-none absolute top-0 right-0 h-full w-10 opacity-0"
  />
  <button
    type="button"
    onclick={openCalendarPicker}
    aria-label="Open calendar picker"
    title="Open calendar picker"
    class="absolute top-1/2 right-1 flex h-8 w-8 -translate-y-1/2 items-center justify-center rounded-md text-slate-500 transition-colors hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
  >
    <Calendar class="h-4 w-4" />
  </button>
</div>
{#if showError}
  <p id={`${id}-error`} role="alert" class="mt-1 text-[11px] text-rose-600 dark:text-rose-400">
    {invalidMsg}
  </p>
{/if}
