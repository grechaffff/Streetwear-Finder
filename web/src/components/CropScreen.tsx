import { useCallback, useRef, useState } from 'react';
import ReactCrop, { type Crop, type PixelCrop, centerCrop, makeAspectCrop } from 'react-image-crop';
import 'react-image-crop/dist/ReactCrop.css';

interface CropScreenProps {
  imageUrl: string;
  onDone: (croppedFile: File) => void;
  onSkip: () => void;
  onBack: () => void;
}

async function getCroppedBlob(img: HTMLImageElement, cropPx: PixelCrop, zoom: number): Promise<Blob> {
  const canvas = document.createElement('canvas');

  // img.width is the zoomed layout width, so scale accounts for zoom automatically
  const scaleX = img.naturalWidth / (img.width / zoom);
  const scaleY = img.naturalHeight / (img.height / zoom);

  canvas.width = Math.round(cropPx.width * scaleX);
  canvas.height = Math.round(cropPx.height * scaleY);

  const ctx = canvas.getContext('2d')!;
  ctx.drawImage(
    img,
    cropPx.x * scaleX,
    cropPx.y * scaleY,
    cropPx.width * scaleX,
    cropPx.height * scaleY,
    0, 0,
    canvas.width,
    canvas.height,
  );

  return new Promise<Blob>((resolve, reject) => {
    canvas.toBlob(
      (blob) => { if (blob) resolve(blob); else reject(new Error('toBlob failed')); },
      'image/jpeg',
      0.92,
    );
  });
}

function initCrop(width: number, height: number): Crop {
  return centerCrop(
    makeAspectCrop({ unit: '%', width: 80 }, width / height, width, height),
    width,
    height,
  );
}

export function CropScreen({ imageUrl, onDone, onSkip, onBack }: CropScreenProps) {
  const imgRef = useRef<HTMLImageElement>(null);
  const [crop, setCrop] = useState<Crop>();
  const [completedCrop, setCompletedCrop] = useState<PixelCrop>();
  const [zoom, setZoom] = useState(1);
  const [loading, setLoading] = useState(false);

  const onImageLoad = useCallback((e: React.SyntheticEvent<HTMLImageElement>) => {
    const { width, height } = e.currentTarget;
    setCrop(initCrop(width, height));
  }, []);

  const handleZoom = (next: number) => {
    setZoom(next);
    // reset crop when zoom changes so handles stay visible
    if (imgRef.current) {
      const { width, height } = imgRef.current;
      setCrop(initCrop(width, height));
    }
  };

  const handleDone = async () => {
    if (!imgRef.current || !completedCrop) return;
    setLoading(true);
    try {
      const blob = await getCroppedBlob(imgRef.current, completedCrop, zoom);
      const file = new File([blob], 'cropped.jpg', { type: 'image/jpeg' });
      onDone(file);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="crop-screen">
      <div className="crop-header">
        <button className="crop-back-btn" type="button" onClick={onBack}>←</button>
        <span className="crop-title">Выбери область</span>
        <button className="crop-skip-btn" type="button" onClick={onSkip}>Пропустить</button>
      </div>

      <div className="crop-hint">
        Тяни за углы и края рамки · приближай слайдером
      </div>

      <div className="crop-area">
        <ReactCrop
          crop={crop}
          onChange={setCrop}
          onComplete={setCompletedCrop}
          ruleOfThirds
          style={{ maxWidth: '100%' }}
        >
          <img
            ref={imgRef}
            src={imageUrl}
            alt="crop"
            onLoad={onImageLoad}
            style={{
              width: `${zoom * 100}%`,
              maxWidth: 'none',
              display: 'block',
            }}
          />
        </ReactCrop>
      </div>

      <div className="crop-zoom-row">
        <span className="crop-zoom-icon">−</span>
        <input
          className="crop-zoom-slider"
          type="range"
          min={1}
          max={3}
          step={0.05}
          value={zoom}
          onChange={(e) => handleZoom(Number(e.target.value))}
        />
        <span className="crop-zoom-icon">+</span>
        <span className="crop-zoom-val">{Math.round(zoom * 10) / 10}×</span>
      </div>

      <div className="crop-actions">
        <button
          className="primary-button"
          type="button"
          onClick={handleDone}
          disabled={loading || !completedCrop}
        >
          {loading ? <span className="btn-spinner" /> : 'Готово — распознать'}
        </button>
      </div>
    </div>
  );
}
