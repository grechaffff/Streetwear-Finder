import { useCallback, useState } from 'react';
import Cropper from 'react-easy-crop';
import type { Area } from 'react-easy-crop';

interface CropScreenProps {
  imageUrl: string;
  onDone: (croppedFile: File) => void;
  onSkip: () => void;
  onBack: () => void;
}

async function getCroppedBlob(imageSrc: string, cropArea: Area): Promise<Blob> {
  const img = await new Promise<HTMLImageElement>((resolve, reject) => {
    const i = new Image();
    i.onload = () => resolve(i);
    i.onerror = reject;
    i.src = imageSrc;
  });

  const canvas = document.createElement('canvas');
  canvas.width = cropArea.width;
  canvas.height = cropArea.height;
  const ctx = canvas.getContext('2d')!;
  ctx.drawImage(
    img,
    cropArea.x, cropArea.y,
    cropArea.width, cropArea.height,
    0, 0,
    cropArea.width, cropArea.height,
  );

  return new Promise<Blob>((resolve, reject) => {
    canvas.toBlob((blob) => {
      if (blob) resolve(blob);
      else reject(new Error('canvas toBlob failed'));
    }, 'image/jpeg', 0.92);
  });
}

export function CropScreen({ imageUrl, onDone, onSkip, onBack }: CropScreenProps) {
  const [crop, setCrop] = useState({ x: 0, y: 0 });
  const [zoom, setZoom] = useState(1);
  const [croppedArea, setCroppedArea] = useState<Area | null>(null);
  const [loading, setLoading] = useState(false);

  const onCropComplete = useCallback((_: Area, areaPixels: Area) => {
    setCroppedArea(areaPixels);
  }, []);

  const handleDone = async () => {
    if (!croppedArea) return;
    setLoading(true);
    try {
      const blob = await getCroppedBlob(imageUrl, croppedArea);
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

      <div className="crop-hint">Выдели одежду — это повысит точность распознавания</div>

      <div className="crop-area">
        <Cropper
          image={imageUrl}
          crop={crop}
          zoom={zoom}
          aspect={undefined}
          onCropChange={setCrop}
          onZoomChange={setZoom}
          onCropComplete={onCropComplete}
          style={{
            containerStyle: { background: '#0b0b0d' },
            cropAreaStyle: {
              border: '2px solid #b7ff3c',
              boxShadow: '0 0 0 9999px rgba(0,0,0,0.55)',
            },
          }}
          objectFit="contain"
        />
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
          onChange={(e) => setZoom(Number(e.target.value))}
        />
        <span className="crop-zoom-icon">+</span>
      </div>

      <div className="crop-actions">
        <button className="primary-button" type="button" onClick={handleDone} disabled={loading}>
          {loading ? <span className="btn-spinner" /> : 'Готово — распознать'}
        </button>
      </div>
    </div>
  );
}
