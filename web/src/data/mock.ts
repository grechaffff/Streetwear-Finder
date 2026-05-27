import type { DetectionResult } from '../types';

const mockDupeStores = [
  { id: 'wb', name: 'Wildberries', type: 'Маркетплейс' as const, price: '1 800 ₽', label: 'Найти', url: '#' },
  { id: 'oz', name: 'Ozon', type: 'Маркетплейс' as const, price: '1 800 ₽', label: 'Найти', url: '#' },
  { id: 'av', name: 'Avito', type: 'Ресейл' as const, price: '1 800 ₽', label: 'Найти', url: '#' },
];

const mockOriginalStores = [
  { id: 'pz', name: 'Poizon', type: 'Маркетплейс' as const, price: '8 500 ₽', label: 'Найти', url: '#' },
  { id: 'bs', name: 'Brandshop', type: 'Маркетплейс' as const, price: '8 500 ₽', label: 'Найти', url: '#' },
];

export const mockResult: DetectionResult = {
  brand: 'Stüssy',
  brandHypothesis: '',
  itemTitle: 'Nylon shell jacket',
  category: 'Ветровка',
  confidence: 82,
  note: 'Схожесть по силуэту, посадке и контрастной графике на груди.',
  stores: [...mockOriginalStores, ...mockDupeStores],
  searchQueries: [
    'ветровка мужская оверсайз чёрная нейлон',
    'ветровка свободная с принтом грудь',
    'Stussy nylon shell jacket black',
  ],
  originalStores: mockOriginalStores,
  dupeStores: mockDupeStores,
  brandQueries: ['Stussy nylon shell jacket black', 'Stussy windbreaker'],
  styleQueriesRU: [
    'ветровка мужская оверсайз чёрная нейлон',
    'ветровка свободная с принтом грудь',
    'куртка мужская тонкая нейлон чёрная',
  ],
  priceOriginal: '7 500 – 9 500 ₽',
  priceDupe: '1 200 – 2 500 ₽',
  similarItems: [
    {
      id: 'i1',
      brand: 'Carhartt WIP',
      title: 'Detroit lightweight jacket',
      price: '14 500 ₽',
      reason: 'Похожий крой и контрастная молния',
    },
    {
      id: 'i2',
      brand: 'Supreme',
      title: 'Paneled track jacket',
      price: '22 000 ₽',
      reason: 'Схожий спортивный силуэт',
    },
    {
      id: 'i3',
      brand: 'A-COLD-WALL*',
      title: 'Technical zip shell',
      price: '31 900 ₽',
      reason: 'Похожая фактура и посадка',
    },
  ],
  similarBrands: [
    {
      id: 'b1',
      name: 'Carhartt WIP',
      note: 'Функциональный workwear-почерк',
    },
    {
      id: 'b2',
      name: 'Stüssy',
      note: 'Классический streetwear-силуэт',
    },
    {
      id: 'b3',
      name: 'Supreme',
      note: 'Похожие архивные куртки',
    },
    {
      id: 'b4',
      name: 'C.P. Company',
      note: 'Техничные детали и форма',
    },
  ],
};

export const onboardingSlides = [
  {
    title: 'Загрузи фото',
    text: 'Сделай снимок вещи или выбери фото из галереи прямо в Telegram Mini App.',
  },
  {
    title: 'Мы найдём бренд',
    text: 'Покажем вероятный бренд, категорию вещи и уровень уверенности модели.',
  },
  {
    title: 'Сравни и купи',
    text: 'Открой похожие вещи и переходи в маркетплейсы, официальные магазины или ресейл.',
  },
];

export const analysisSteps = [
  'Проверяем силуэт и форму изделия',
  'Ищем логотипы, принты и фурнитуру',
  'Подбираем магазины и похожие вещи',
];
