import type { DetectionResult } from '../types';

export const mockResult: DetectionResult = {
  brand: 'Stüssy',
  itemTitle: 'Nylon shell jacket',
  category: 'Ветровка',
  confidence: 82,
  note: 'Схожесть по силуэту, посадке и контрастной графике на груди.',
  stores: [
    {
      id: 's1',
      name: 'Lamoda',
      type: 'Маркетплейс',
      price: '12 990 ₽',
      label: 'Похожий товар',
      url: '#',
    },
    {
      id: 's2',
      name: 'Farfetch',
      type: 'Официальный',
      price: '18 400 ₽',
      label: 'Новая коллекция',
      url: '#',
    },
    {
      id: 's3',
      name: 'StockX',
      type: 'Ресейл',
      price: 'от $165',
      label: 'Ресейл-цена',
      url: '#',
    },
  ],
  searchQueries: [
    'Stussy nylon shell jacket black',
    'Stussy windbreaker vintage',
    'Stussy stock jacket 90s',
    'Stussy script logo outerwear',
    'Stussy nylon jacket grailed',
  ],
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
