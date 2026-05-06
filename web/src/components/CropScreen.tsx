import { useCallback, useEffect, useRef, useState } from 'react';

interface CropScreenProps {
  imageUrl: string;
  onDone: (croppedFile: File) => void;
  onSkip: () => void;
  onBack: () => void;
}

type DragMode = 'pan' | 'tl' | 'tr' | 'bl' | 'br' | 'top' | 'bottom' | 'left' | 'right';

interface FrameRect { x: number; y: number; w: number; h: number }

function makeInitFrame(aw: number, ah: number): FrameRect {
  const pad = 24;
  const fw = aw - pad * 2;
  const fh = Math.min(fw, ah - pad * 2);
  return { x: pad, y: (ah - fh) / 2, w: fw, h: fh };
}

async function getCroppedBlob(
  img: HTMLImageElement,
  frame: FrameRect,
  areaW: number, areaH: number,
  panX: number, panY: number,
  zoom: number,
  baseW: number, baseH: number,
): Promise<Blob> {
  const scaleX = img.naturalWidth  / baseW;
  const scaleY = img.naturalHeight / baseH;

  // where image top-left is in crop-area coords (image is flex-centered + pan)
  const imgLeft = (areaW - baseW * zoom) / 2 + panX;
  const imgTop  = (areaH - baseH * zoom) / 2 + panY;

  // frame in unzoomed image pixel coords
  const cx = (frame.x - imgLeft) / zoom;
  const cy = (frame.y - imgTop)  / zoom;
  const cw = frame.w / zoom;
  const ch = frame.h / zoom;

  // clamp to image bounds
  const x1 = Math.max(0, cx);
  const y1 = Math.max(0, cy);
  const x2 = Math.min(baseW, cx + cw);
  const y2 = Math.min(baseH, cy + ch);

  const canvas = document.createElement('canvas');
  canvas.width  = Math.round((x2 - x1) * scaleX);
  canvas.height = Math.round((y2 - y1) * scaleY);
  if (canvas.width < 1 || canvas.height < 1) throw new Error('crop is empty');

  const ctx = canvas.getContext('2d')!;
  ctx.drawImage(img,
    x1 * scaleX, y1 * scaleY, (x2 - x1) * scaleX, (y2 - y1) * scaleY,
    0, 0, canvas.width, canvas.height,
  );

  // PNG for small crops (lossless — avoids double JPEG compression on backend)
  const usePng = canvas.width < 800 || canvas.height < 800;
  return new Promise<Blob>((resolve, reject) => {
    canvas.toBlob(
      b => b ? resolve(b) : reject(new Error('toBlob failed')),
      usePng ? 'image/png' : 'image/jpeg',
      usePng ? undefined : 0.95,
    );
  });
}

async function normalizeToFile(img: HTMLImageElement): Promise<File | null> {
  try {
    const canvas = document.createElement('canvas');
    canvas.width  = img.naturalWidth;
    canvas.height = img.naturalHeight;
    const ctx = canvas.getContext('2d');
    if (!ctx) return null;
    ctx.drawImage(img, 0, 0);
    const blob = await new Promise<Blob | null>(resolve =>
      canvas.toBlob(resolve, 'image/jpeg', 0.92)
    );
    if (!blob) return null;
    return new File([blob], 'image.jpg', { type: 'image/jpeg' });
  } catch {
    return null;
  }
}

export function CropScreen({ imageUrl, onDone, onSkip, onBack }: CropScreenProps) {
  const imgRef     = useRef<HTMLImageElement>(null);
  const areaRef    = useRef<HTMLDivElement>(null);
  const wrapperRef = useRef<HTMLDivElement>(null);

  const [zoom, setZoom]         = useState(1);
  const [pan,  setPan]          = useState({ x: 0, y: 0 });
  const [baseSize, setBaseSize] = useState({ w: 0, h: 0 });
  const [frame, setFrame]       = useState<FrameRect>({ x: 0, y: 0, w: 0, h: 0 });
  const [loading, setLoading]   = useState(false);

  // refs to avoid stale closures in pointer handlers
  const sr = useRef({ zoom: 1, baseW: 0, baseH: 0, panX: 0, panY: 0 });
  const fr = useRef<FrameRect>({ x: 0, y: 0, w: 0, h: 0 });

  const dragMode  = useRef<DragMode | null>(null);
  const dragStart = useRef({ mx: 0, my: 0, panX: 0, panY: 0, fx: 0, fy: 0, fw: 0, fh: 0 });

  const cl = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));

  const clampPan = useCallback((px: number, py: number, z: number, bw: number, bh: number) => {
    const el = areaRef.current;
    if (!el || !bw) return { x: px, y: py };
    const mx = Math.max(0, (bw * z - el.clientWidth)  / 2);
    const my = Math.max(0, (bh * z - el.clientHeight) / 2);
    return { x: cl(px, -mx, mx), y: cl(py, -my, my) };
  }, []);

  const applyFrame = (f: FrameRect) => { fr.current = f; setFrame(f); };

  const initFrame = useCallback(() => {
    const el = areaRef.current;
    if (!el) return;
    const f = makeInitFrame(el.clientWidth, el.clientHeight);
    applyFrame(f);
  }, []);

  useEffect(() => {
    const el = areaRef.current;
    if (!el) return;
    const ro = new ResizeObserver(initFrame);
    ro.observe(el);
    return () => ro.disconnect();
  }, [initFrame]);

  const onImageLoad = useCallback((e: React.SyntheticEvent<HTMLImageElement>) => {
    const { width, height } = e.currentTarget;
    sr.current.baseW = width;
    sr.current.baseH = height;
    setBaseSize({ w: width, h: height });
    initFrame();
  }, [initFrame]);

  const changeZoom = (z: number) => {
    if (z === 1) {
      sr.current = { ...sr.current, zoom: 1, panX: 0, panY: 0 };
      setZoom(1); setPan({ x: 0, y: 0 });
      return;
    }
    const dz = z - sr.current.zoom;
    const raw = { x: sr.current.panX - (dz * sr.current.baseW) / 2, y: sr.current.panY - (dz * sr.current.baseH) / 2 };
    const c = clampPan(raw.x, raw.y, z, sr.current.baseW, sr.current.baseH);
    sr.current = { ...sr.current, zoom: z, panX: c.x, panY: c.y };
    setZoom(z); setPan(c);
  };

  const onPointerDown = (e: React.PointerEvent<HTMLDivElement>) => {
    const t = e.target as Element;
    const h = t.closest('[data-handle]');
    dragMode.current = h ? (h.getAttribute('data-handle') as DragMode) : 'pan';
    dragStart.current = {
      mx: e.clientX, my: e.clientY,
      panX: sr.current.panX, panY: sr.current.panY,
      fx: fr.current.x, fy: fr.current.y, fw: fr.current.w, fh: fr.current.h,
    };
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  };

  const onPointerMove = (e: React.PointerEvent) => {
    const mode = dragMode.current;
    if (!mode) return;
    const dx = e.clientX - dragStart.current.mx;
    const dy = e.clientY - dragStart.current.my;

    if (mode === 'pan') {
      const c = clampPan(
        dragStart.current.panX + dx,
        dragStart.current.panY + dy,
        sr.current.zoom, sr.current.baseW, sr.current.baseH,
      );
      sr.current.panX = c.x; sr.current.panY = c.y;
      // Прямой DOM-апдейт без React re-render — плавно на мобиле
      if (wrapperRef.current) {
        wrapperRef.current.style.transform = `translate(${c.x}px, ${c.y}px)`;
      }
      return;
    }

    const MIN = 60;
    const el = areaRef.current;
    const aw = el?.clientWidth  ?? 0;
    const ah = el?.clientHeight ?? 0;
    const { fx, fy, fw, fh } = dragStart.current;
    let nx = fx, ny = fy, nw = fw, nh = fh;

    if (mode === 'tl')    { nx = fx + dx; ny = fy + dy; nw = fw - dx; nh = fh - dy; }
    if (mode === 'tr')    { ny = fy + dy; nw = fw + dx; nh = fh - dy; }
    if (mode === 'bl')    { nx = fx + dx; nw = fw - dx; nh = fh + dy; }
    if (mode === 'br')    { nw = fw + dx; nh = fh + dy; }
    if (mode === 'top')   { ny = fy + dy; nh = fh - dy; }
    if (mode === 'bottom'){ nh = fh + dy; }
    if (mode === 'left')  { nx = fx + dx; nw = fw - dx; }
    if (mode === 'right') { nw = fw + dx; }

    nw = cl(nw, MIN, aw - nx);
    nh = cl(nh, MIN, ah - ny);
    nx = cl(nx, 0, aw - MIN);
    ny = cl(ny, 0, ah - MIN);
    applyFrame({ x: nx, y: ny, w: nw, h: nh });
  };

  const onPointerUp = () => {
    // Синхронизируем React state один раз после drag (не на каждый move)
    if (dragMode.current === 'pan') {
      setPan({ x: sr.current.panX, y: sr.current.panY });
    }
    dragMode.current = null;
  };

  const handleDone = async () => {
    const img = imgRef.current;
    const el  = areaRef.current;
    if (!img || !el) return;
    setLoading(true);
    try {
      const blob = await getCroppedBlob(
        img, fr.current,
        el.clientWidth, el.clientHeight,
        sr.current.panX, sr.current.panY,
        sr.current.zoom, sr.current.baseW, sr.current.baseH,
      );
      const isPng = blob.type === 'image/png';
      onDone(new File([blob], isPng ? 'cropped.png' : 'cropped.jpg', { type: blob.type }));
    } catch {
      setLoading(false);
    }
  };

  const hasBase = baseSize.w > 0;
  const { x: fx, y: fy, w: fw, h: fh } = frame;

  return (
    <div className="crop-screen">
      <div className="crop-header">
        <button className="crop-back-btn" type="button" onClick={onBack}>←</button>
        <span className="crop-title">Выбери область</span>
        <button
          className="crop-skip-btn"
          type="button"
          onClick={async () => {
            const img = imgRef.current;
            if (img?.complete && img.naturalWidth > 0) {
              const file = await normalizeToFile(img);
              if (file) { onDone(file); return; }
            }
            onSkip();
          }}
        >Пропустить</button>
      </div>

      <div className="crop-hint">
        Тяни за углы рамки · двигай фото · приближай слайдером
      </div>

      <div
        ref={areaRef}
        className="crop-area"
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerCancel={onPointerUp}
      >
        {/* Image — flex-centered + pan translate */}
        <div
          ref={wrapperRef}
          className="crop-zoom-wrapper"
          style={{ transform: `translate(${pan.x}px, ${pan.y}px)` }}
        >
          <img
            ref={imgRef}
            src={imageUrl}
            alt="crop"
            onLoad={onImageLoad}
            draggable={false}
            style={hasBase
              ? { display: 'block', width: `${baseSize.w * zoom}px`, height: 'auto', maxWidth: 'none', maxHeight: 'none', userSelect: 'none' }
              : { display: 'block', maxHeight: '55vh', maxWidth: '100%', userSelect: 'none' }
            }
          />
        </div>

        {/* Fixed frame overlay */}
        {fw > 0 && (
          <>
            {/* Dark areas outside frame using 4 absolute rects */}
            <div className="crop-shade crop-shade--top"    style={{ height: fy }} />
            <div className="crop-shade crop-shade--bottom" style={{ top: fy + fh }} />
            <div className="crop-shade crop-shade--left"   style={{ top: fy, height: fh, width: fx }} />
            <div className="crop-shade crop-shade--right"  style={{ top: fy, height: fh, left: fx + fw }} />

            {/* Frame border + grid */}
            <div className="crop-frame" style={{ left: fx, top: fy, width: fw, height: fh }}>
              {/* Rule-of-thirds grid */}
              <div className="crop-grid-v" style={{ left: '33.33%' }} />
              <div className="crop-grid-v" style={{ left: '66.66%' }} />
              <div className="crop-grid-h" style={{ top: '33.33%' }} />
              <div className="crop-grid-h" style={{ top: '66.66%' }} />

              {/* Corner handles */}
              <div data-handle="tl" className="crop-handle crop-handle--tl" />
              <div data-handle="tr" className="crop-handle crop-handle--tr" />
              <div data-handle="bl" className="crop-handle crop-handle--bl" />
              <div data-handle="br" className="crop-handle crop-handle--br" />

              {/* Edge handles (invisible, for dragging edges) */}
              <div data-handle="top"    className="crop-edge crop-edge--top" />
              <div data-handle="bottom" className="crop-edge crop-edge--bottom" />
              <div data-handle="left"   className="crop-edge crop-edge--left" />
              <div data-handle="right"  className="crop-edge crop-edge--right" />
            </div>
          </>
        )}
      </div>

      <div className="crop-zoom-row">
        <span className="crop-zoom-icon">−</span>
        <input
          className="crop-zoom-slider"
          type="range" min={1} max={3} step={0.05}
          value={zoom}
          onChange={(e) => changeZoom(Number(e.target.value))}
        />
        <span className="crop-zoom-icon">+</span>
        <span className="crop-zoom-val">{Math.round(zoom * 10) / 10}×</span>
      </div>

      <div className="crop-actions">
        <button
          className="primary-button"
          type="button"
          onClick={handleDone}
          disabled={loading}
        >
          {loading ? <span className="btn-spinner" /> : 'Готово — распознать'}
        </button>
      </div>
    </div>
  );
}
