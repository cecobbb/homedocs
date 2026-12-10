import { parseOcrText, type ParsedScanResult } from './ocrParser';

export const OCR_LANGUAGES = [
  { code: 'eng', label: 'English' },
  { code: 'eng+bul', label: 'EN + BG' },
  { code: 'eng+deu', label: 'EN + DE' },
  { code: 'eng+fra', label: 'EN + FR' },
  { code: 'eng+spa', label: 'EN + ES' },
] as const;

export interface OcrProgress {
  status: string;
  progress: number;
}

const MAX_OCR_EDGE = 2000;

async function loadImageSource(
  file: File,
): Promise<{ width: number; height: number; draw: (ctx: CanvasRenderingContext2D, w: number, h: number) => void; release: () => void }> {
  if (typeof createImageBitmap === 'function') {
    try {
      const bitmap = await createImageBitmap(file);
      return {
        width: bitmap.width,
        height: bitmap.height,
        draw: (ctx, w, h) => ctx.drawImage(bitmap, 0, 0, w, h),
        release: () => bitmap.close(),
      };
    } catch {
      // Fallback to HTMLImageElement below
    }
  }

  const url = URL.createObjectURL(file);
  try {
    const img = await new Promise<HTMLImageElement>((resolve, reject) => {
      const el = new Image();
      el.onload = () => resolve(el);
      el.onerror = () => reject(new Error('Failed to decode image'));
      el.src = url;
    });
    return {
      width: img.naturalWidth || img.width,
      height: img.naturalHeight || img.height,
      draw: (ctx, w, h) => ctx.drawImage(img, 0, 0, w, h),
      release: () => URL.revokeObjectURL(url),
    };
  } catch (err) {
    URL.revokeObjectURL(url);
    throw err;
  }
}

export async function preprocessImageForOcr(file: File): Promise<HTMLCanvasElement> {
  const source = await loadImageSource(file);
  try {
    const longest = Math.max(source.width, source.height) || 1;
    const scale = longest > MAX_OCR_EDGE ? MAX_OCR_EDGE / longest : 1;
    const width = Math.max(1, Math.round(source.width * scale));
    const height = Math.max(1, Math.round(source.height * scale));

    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext('2d', { willReadFrequently: true });
    if (!ctx) return canvas;

    source.draw(ctx, width, height);

    // Grayscale + mild contrast boost for sharper receipt/document OCR
    const imageData = ctx.getImageData(0, 0, width, height);
    const data = imageData.data;
    const contrast = 1.25;
    for (let i = 0; i < data.length; i += 4) {
      const lum = 0.299 * data[i] + 0.587 * data[i + 1] + 0.114 * data[i + 2];
      const boosted = Math.max(0, Math.min(255, (lum - 128) * contrast + 128));
      data[i] = boosted;
      data[i + 1] = boosted;
      data[i + 2] = boosted;
    }
    ctx.putImageData(imageData, 0, 0);

    return canvas;
  } finally {
    source.release();
  }
}

function mapProgressStatus(raw: string): string {
  const s = raw.toLowerCase();
  if (s.includes('loading tesseract') || s.includes('initializing tesseract') || s.includes('loading core')) {
    return 'Loading OCR engine...';
  }
  if (s.includes('loading language') || s.includes('initializing api')) {
    return 'Downloading language data...';
  }
  if (s.includes('recognizing')) {
    return 'Reading text...';
  }
  return 'Preparing scan...';
}

export async function scanImageFile(
  file: File,
  lang = 'eng',
  onProgress?: (info: OcrProgress) => void,
  signal?: AbortSignal,
): Promise<{ parsed: ParsedScanResult; confidence: number }> {
  if (signal?.aborted) {
    throw new DOMException('Scan cancelled', 'AbortError');
  }

  onProgress?.({ status: 'Preparing image...', progress: 0.05 });
  const canvas = await preprocessImageForOcr(file);
  if (signal?.aborted) {
    throw new DOMException('Scan cancelled', 'AbortError');
  }

  onProgress?.({ status: 'Loading OCR engine...', progress: 0.15 });
  const { createWorker } = await import('tesseract.js');
  if (signal?.aborted) {
    throw new DOMException('Scan cancelled', 'AbortError');
  }

  const worker = await createWorker(lang, 1, {
    logger: (msg) => {
      if (signal?.aborted) return;
      onProgress?.({
        status: mapProgressStatus(msg.status),
        progress: typeof msg.progress === 'number' ? msg.progress : 0,
      });
    },
  });

  const onAbort = () => {
    void worker.terminate();
  };
  signal?.addEventListener('abort', onAbort, { once: true });

  try {
    if (signal?.aborted) {
      throw new DOMException('Scan cancelled', 'AbortError');
    }
    const result = await worker.recognize(canvas);
    if (signal?.aborted) {
      throw new DOMException('Scan cancelled', 'AbortError');
    }
    return {
      parsed: parseOcrText(result.data.text),
      confidence: Math.round(result.data.confidence ?? 0),
    };
  } finally {
    signal?.removeEventListener('abort', onAbort);
    await worker.terminate();
  }
}
