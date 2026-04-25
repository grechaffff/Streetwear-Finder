import { useCallback, useRef, useState } from 'react';
import ReactCrop, { type Crop, type PixelCrop, centerCrop, makeAspectCrop } from 'react-image-crop';
import 'react-image-crop/dist/ReactCrop.css';

interface CropScreenProps {
  imageUrl: string;
  onDone: (croppedFile: File) => void;
  onSkip: () => void;
  onBack: () => void;
}

async function getCroppedBlob(img: HTMLImageElement, cropPx: PixelCrop): Promise<Blob> {
  const scaleX = img.naturalWidth / img.width;
  const scaleY = img.naturalHeight / img.height;

  const canvas = document.createElement('canvas');
  canvas.width  = Math.round(cropPx.width  * scaleX);
  canvas.height = Math.round(cropPx.height * scaleY);

  const ctx = canvas.getContext('2d')!;
  ctx.drawImage(
    img,
    cropPx.x * scaleX, cropPx.y * scaleY,
    cropPx.width * scaleX, cropPx.height * scaleY,
    0, 0, canvas.width, canvas.height,
  );

  return new Promise<Blob>((resolve, reject) => {
    canvas.toBlob(
      (blob) => { if (blob) resolve(blob); else reject(new Error('toBlob failed')); },
      'image/jpeg', 0.92,
    );
  });
}

function initCrop(w: number, h: number): Crop {
  return centerCrop(makeAspectCrop({ unit: '%', width: 80 }, w / h, w, h), w, h);
}

export function CropScreen({ imageUrl, onDone, onSkip, onBack }: CropScreenProps) {
  const imgRef       = useRef<HTMLImageElement>(null);
  const areaRef      = useRef<HTMLDivElement>(null);
  const [crop, setCrop]         = useState<Crop>();
  const [done, setDone]         = useState<PixelCrop>();
  const [zoom, setZoom]         = useState(1);
  const [pan,  setPan]          = useState({ x: 0, y: 0 });
  const [baseSize, setBaseSize] = useState({ w: 0, h: 0 });
  const [loading, setLoading]   = useState(false);

  const dragging  = useRef(false);
  const panOrigin = useRef({ mx: 0, my: 0, px: 0, py: 0 });
  // актуальные zoom/baseSize/pan без closure-lag для clamp внутри handlers
  const stateRef  = useRef({ zoom: 1, baseW: 0, baseH: 0, panX: 0, panY: 0 });

  const clamp = (x: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, x));

  const clampPan = (px: number, py: number, z: number, bw: number, bh: number) => {
    const area = areaRef.current;
    if (!area || !bw) return { x: px, y: py };
    const maxX = Math.max(0, (bw * z - area.clientWidth)  / 2);
    const maxY = Math.max(0, (bh * z - area.clientHeight) / 2);
    return { x: clamp(px, -maxX, maxX), y: clamp(py, -maxY, maxY) };
  };

  const onImageLoad = useCallback((e: React.SyntheticEvent<HTMLImageElement>) => {
    const { width, height } = e.currentTarget;
    stateRef.current.baseW = width;
    stateRef.current.baseH = height;
    setBaseSize({ w: width, h: height });
    setCrop(initCrop(width, height));
  }, []);

  const changeZoom = (z: number) => {
    const { baseW, baseH } = stateRef.current;
    if (z === 1) {
      stateRef.current.zoom = 1;
      stateRef.current.panX = 0;
      stateRef.current.panY = 0;
      setZoom(1);
      setPan({ x: 0, y: 0 });
      return;
    }
    const dz = z - stateRef.current.zoom;
    const raw = {
      x: stateRef.current.panX - (dz * baseW) / 2,
      y: stateRef.current.panY - (dz * baseH) / 2,
    };
    const clamped = clampPan(raw.x, raw.y, z, baseW, baseH);
    stateRef.current.zoom = z;
    stateRef.current.panX = clamped.x;
    stateRef.current.panY = clamped.y;
    setZoom(z);
    setPan(clamped);
  };

  // Пан только по фону, не по рамке/ручкам кропа
  const onPanDown = (e: React.PointerEvent) => {
    const t = e.target as Element;
    if (
      t.closest('.ReactCrop__crop-selection') ||
      t.closest('.ReactCrop__drag-handle') ||
      t.closest('.ReactCrop__drag-bar')
    ) return;

    dragging.current = true;
    panOrigin.current = {
      mx: e.clientX, my: e.clientY,
      px: stateRef.current.panX, py: stateRef.current.panY,
    };
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  };

  const onPanMove = (e: React.PointerEvent) => {
    if (!dragging.current) return;
    const { zoom: z, baseW, baseH } = stateRef.current;
    const raw = {
      x: panOrigin.current.px + (e.clientX - panOrigin.current.mx),
      y: panOrigin.current.py + (e.clientY - panOrigin.current.my),
    };
    const clamped = clampPan(raw.x, raw.y, z, baseW, baseH);
    stateRef.current.panX = clamped.x;
    stateRef.current.panY = clamped.y;
    setPan(clamped);
  };

  const onPanUp = () => { dragging.current = false; };

  const handleDone = async () => {
    if (!imgRef.current || !done) return;
    setLoading(true);
    try {
      const blob = await getCroppedBlob(imgRef.current, done);
      onDone(new File([blob], 'cropped.jpg', { type: 'image/jpeg' }));
    } finally {
      setLoading(false);
    }
  };

  const hasBase = baseSize.w > 0;

  return (
    <div className="crop-screen">
      <div className="crop-header">
        <button className="crop-back-btn" type="button" onClick={onBack}>←</button>
        <span className="crop-title">Выбери область</span>
        <button className="crop-skip-btn" type="button" onClick={onSkip}>Пропустить</button>
      </div>

      <div className="crop-hint">
        Тяни за углы и края рамки · двигай фото пальцем · приближай слайдером
      </div>

      <div
        ref={areaRef}
        className="crop-area"
        onPointerDown={onPanDown}
        onPointerMove={onPanMove}
        onPointerUp={onPanUp}
        onPointerCancel={onPanUp}
      >
        {/* Только translate для пана — scale не используем, чтобы img.width оставался корректным */}
        <div
          className="crop-zoom-wrapper"
          style={{ transform: `translate(${pan.x}px, ${pan.y}px)` }}
        >
          <ReactCrop
            crop={crop}
            onChange={setCrop}
            onComplete={setDone}
            ruleOfThirds
          >
            <img
              ref={imgRef}
              src={imageUrl}
              alt="crop"
              onLoad={onImageLoad}
              style={hasBase
                ? { display: 'block', width: `${baseSize.w * zoom}px`, height: 'auto', maxWidth: 'none', maxHeight: 'none' }
                : { display: 'block', maxHeight: '55vh', maxWidth: '100%' }
              }
            />
          </ReactCrop>
        </div>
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
          disabled={loading || !done}
        >
          {loading ? <span className="btn-spinner" /> : 'Готово — распознать'}
        </button>
      </div>
    </div>
  );
}
