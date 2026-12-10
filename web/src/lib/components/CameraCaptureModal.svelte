<script lang="ts">
  import { untrack } from 'svelte';
  import { Camera, FolderOpen, RefreshCw, X } from '@lucide/svelte';

  interface Props {
    open: boolean;
    onCapture: (file: File) => void;
    onClose: () => void;
    onFallbackFile: () => void;
  }

  let { open, onCapture, onClose, onFallbackFile }: Props = $props();

  let dialogEl: HTMLDialogElement | undefined = $state();
  let videoEl: HTMLVideoElement | undefined = $state();
  let pressedOutside = false;

  let facingMode = $state<'environment' | 'user'>('environment');
  let starting = $state(false);
  let cameraReady = $state(false);
  let errorMsg = $state('');
  let stream: MediaStream | null = null;
  let streamSession = 0;

  function stopStream() {
    if (stream) {
      for (const track of stream.getTracks()) {
        track.stop();
      }
      stream = null;
    }
    if (videoEl) {
      videoEl.srcObject = null;
    }
    cameraReady = false;
  }

  async function startCamera(mode: 'environment' | 'user') {
    const session = ++streamSession;
    stopStream();
    errorMsg = '';
    starting = true;

    if (typeof navigator === 'undefined' || !navigator.mediaDevices?.getUserMedia) {
      starting = false;
      errorMsg = 'Camera access is not available in this browser context (requires HTTPS or localhost).';
      return;
    }

    try {
      const nextStream = await navigator.mediaDevices.getUserMedia({
        video: {
          facingMode: { ideal: mode },
          width: { ideal: 1920 },
          height: { ideal: 1080 },
        },
        audio: false,
      });

      if (session !== streamSession || !open) {
        for (const t of nextStream.getTracks()) t.stop();
        return;
      }

      stream = nextStream;
      if (videoEl) {
        videoEl.srcObject = nextStream;
        await videoEl.play().catch(() => {});
      }
      cameraReady = true;
    } catch (err) {
      if (session !== streamSession) return;
      const msg = err instanceof Error ? err.message : 'Unable to access camera';
      errorMsg =
        msg.toLowerCase().includes('permission') || msg.toLowerCase().includes('denied')
          ? 'Camera permission was denied. Allow camera access or choose an image file instead.'
          : `Could not start camera: ${msg}`;
    } finally {
      if (session === streamSession) {
        starting = false;
      }
    }
  }

  $effect(() => {
    const el = dialogEl;
    if (!el) return;
    if (open && !el.open) {
      el.showModal();
      untrack(() => {
        void startCamera(facingMode);
      });
    } else if (!open && el.open) {
      streamSession++;
      stopStream();
      el.close();
    }
  });

  $effect(() => {
    return () => {
      streamSession++;
      stopStream();
    };
  });

  function switchCamera() {
    facingMode = facingMode === 'environment' ? 'user' : 'environment';
    void startCamera(facingMode);
  }

  async function capturePhoto() {
    if (!videoEl || !cameraReady) return;
    const width = videoEl.videoWidth || 1280;
    const height = videoEl.videoHeight || 720;

    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    ctx.drawImage(videoEl, 0, 0, width, height);

    const blob = await new Promise<Blob | null>((resolve) =>
      canvas.toBlob((b) => resolve(b), 'image/jpeg', 0.92),
    );
    if (!blob) return;

    const now = new Date();
    const pad = (n: number) => String(n).padStart(2, '0');
    const stamp = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}-${pad(now.getHours())}${pad(now.getMinutes())}${pad(now.getSeconds())}`;
    const file = new File([blob], `scan-${stamp}.jpg`, { type: 'image/jpeg' });

    streamSession++;
    stopStream();
    onCapture(file);
  }

  function isOutside(e: PointerEvent, el: HTMLDialogElement): boolean {
    const r = el.getBoundingClientRect();
    return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
  }

  function handlePointerDown(e: PointerEvent) {
    if (!dialogEl || 'closedBy' in HTMLDialogElement.prototype) return;
    pressedOutside = isOutside(e, dialogEl);
  }

  function handlePointerUp(e: PointerEvent) {
    if (!dialogEl || 'closedBy' in HTMLDialogElement.prototype) return;
    if (pressedOutside && isOutside(e, dialogEl)) {
      dialogEl.close();
    }
    pressedOutside = false;
  }

  function handleClose() {
    streamSession++;
    stopStream();
    if (dialogEl) dialogEl.returnValue = '';
    if (open) onClose();
  }
</script>

<!-- svelte-ignore a11y_autofocus -->
<dialog
  bind:this={dialogEl}
  aria-labelledby="camera-modal-title"
  closedby="any"
  onclose={handleClose}
  onpointerdown={handlePointerDown}
  onpointerup={handlePointerUp}
  class="m-auto w-[min(95vw,44rem)] rounded-2xl border border-slate-200 bg-white p-0 text-slate-900 shadow-2xl dark:border-slate-800 dark:bg-slate-900 dark:text-slate-100"
>
  <div class="flex flex-col">
    <header class="flex items-center justify-between border-b border-slate-200 px-5 py-3.5 dark:border-slate-800">
      <div>
        <h1 id="camera-modal-title" class="text-sm font-semibold tracking-tight">Take Photo for Scan</h1>
        <p class="text-xs text-slate-500 dark:text-slate-400">
          Center the document or receipt inside the frame.
        </p>
      </div>
      <button
        type="button"
        onclick={() => dialogEl?.close()}
        aria-label="Close camera"
        class="rounded-lg p-1.5 text-slate-500 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-white"
      >
        <X class="h-4 w-4" />
      </button>
    </header>

    <div class="relative aspect-video w-full overflow-hidden bg-slate-950">
      <!-- svelte-ignore a11y_media_has_caption -->
      <video
        bind:this={videoEl}
        autoplay
        playsinline
        muted
        class="h-full w-full object-cover {cameraReady ? 'opacity-100' : 'opacity-0'}"
      ></video>

      {#if cameraReady}
        <!-- Subtle framing corner guides -->
        <div class="pointer-events-none absolute inset-6" aria-hidden="true">
          <div class="absolute top-0 left-0 h-5 w-5 rounded-tl border-t-2 border-l-2 border-blue-400/90"></div>
          <div class="absolute top-0 right-0 h-5 w-5 rounded-tr border-t-2 border-r-2 border-blue-400/90"></div>
          <div class="absolute bottom-0 left-0 h-5 w-5 rounded-bl border-b-2 border-l-2 border-blue-400/90"></div>
          <div class="absolute right-0 bottom-0 h-5 w-5 rounded-br border-r-2 border-b-2 border-blue-400/90"></div>
        </div>
      {:else if starting}
        <div class="absolute inset-0 flex items-center justify-center text-xs text-slate-300">
          Starting camera...
        </div>
      {:else if errorMsg}
        <div class="absolute inset-0 flex flex-col items-center justify-center gap-3 p-6 text-center">
          <p class="max-w-sm text-xs leading-relaxed text-slate-200">{errorMsg}</p>
          <button
            type="button"
            onclick={() => {
              dialogEl?.close();
              onFallbackFile();
            }}
            class="inline-flex items-center gap-1.5 rounded-lg bg-blue-600 px-3.5 py-2 text-xs font-medium text-white hover:bg-blue-700"
          >
            <FolderOpen class="h-3.5 w-3.5" />
            <span>Choose Photo Instead</span>
          </button>
        </div>
      {/if}
    </div>

    <footer class="flex items-center justify-between gap-2 border-t border-slate-200 px-5 py-3.5 dark:border-slate-800">
      <button
        type="button"
        disabled={starting}
        onclick={switchCamera}
        class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50 disabled:opacity-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
      >
        <RefreshCw class="h-3.5 w-3.5" />
        <span>Switch Camera</span>
      </button>

      <div class="flex items-center gap-2">
        <button
          type="button"
          onclick={() => dialogEl?.close()}
          class="rounded-lg border border-slate-200 bg-white px-3.5 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200 dark:hover:bg-slate-700"
        >
          Cancel
        </button>
        <button
          type="button"
          autofocus
          disabled={!cameraReady}
          onclick={capturePhoto}
          class="inline-flex items-center gap-1.5 rounded-lg bg-blue-600 px-4 py-2 text-xs font-medium text-white shadow-xs shadow-blue-600/20 hover:bg-blue-700 disabled:opacity-50 dark:bg-blue-600 dark:text-white dark:hover:bg-blue-500"
        >
          <Camera class="h-3.5 w-3.5" />
          <span>Capture Photo</span>
        </button>
      </div>
    </footer>
  </div>
</dialog>
