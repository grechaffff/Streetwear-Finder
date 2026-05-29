package service

import (
	"strings"

	"github.com/streetfinder/app/internal/model"
)

// catalog.go — статические данные о брендах, которые модели врать НЕ доверяем:
// магазины, диапазоны цен, регион. Заполняются на бэке после ответа Vision,
// чтобы (а) не тратить output-токены на повторение справочника, (б) цены не
// "плясали" между запросами, (в) обновление цен не требовало переписывания
// промпта.

// ─── Shop presets ─────────────────────────────────────────────────
// Магазины повторяются для десятков брендов — выносим в общие списки.
var (
	streetwearShops = []string{"Poizon", "Brandshop", "Sneakerhead"}
	luxuryShops     = []string{"TSUM", "Bosco", "Farfetch"}
	sportShops      = []string{"Poizon", "Sneakerhead", "Lamoda"}
	outdoorShops    = []string{"Brandshop", "Sportmaster", "Lamoda"}
	workwearShops   = []string{"Brandshop", "Poizon", "Lamoda"}
	japaneseShops   = []string{"Poizon", "Brandshop", "Farfetch"}
	russianShops    = []string{"Lamoda", "Brandshop", "Ozon"}
	massShops       = []string{"Lamoda", "Ozon", "Wildberries"}

	// dupeShops — всегда одни, для аналогов на маркетплейсах СНГ.
	dupeShops = []string{"Wildberries", "Ozon", "Avito"}
)

// dupePriceByCategory — типичный ценовой диапазон аналога на WB/Ozon по
// категории. Используется когда модель не определила бренд или категория
// бренда не покрыта точечно в каталоге.
var dupePriceByCategory = map[string]string{
	"худи":      "1500-3500",
	"толстовка": "1500-3000",
	"футболка":  "500-1500",
	"лонгслив":  "700-1800",
	"рубашка":   "1000-2500",
	"куртка":    "2500-6000",
	"ветровка":  "1800-4000",
	"пуховик":   "4500-9000",
	"штаны":     "1500-3500",
	"джинсы":    "1800-4000",
	"шорты":     "800-2000",
	"кроссовки": "2500-6000",
	"ботинки":   "3500-7000",
	"кепка":     "500-1500",
	"шапка":     "500-1500",
	"сумка":     "1500-4500",
}

// BrandInfo — справочные данные по бренду.
type BrandInfo struct {
	ShopsOriginal   []string          // куда послать пользователя за оригиналом
	Market          string            // USA/Japan/Korea/Europe/Russia/Global/Mass-market
	DefaultPrice    string            // если категории нет в PriceByCategory — это fallback
	PriceByCategory map[string]string // точные диапазоны по категории
}

// price вернёт PriceByCategory[cat], либо DefaultPrice.
func (b BrandInfo) price(cat string) string {
	if p, ok := b.PriceByCategory[cat]; ok {
		return p
	}
	return b.DefaultPrice
}

// brandCatalog — топ-брендов под СНГ-аудиторию 14-25. Цены в рублях —
// диапазон оригинала на Poizon (включая комиссию 25-40%) или Brandshop direct.
// Ключи — результат normalizeBrand: lowercase, без пробелов/диакритики/пунктуации.
// Один бренд может иметь несколько ключей-алиасов (Carhartt / Carhartt WIP).
var brandCatalog = map[string]BrandInfo{

	// ─── STREETWEAR (popular) ────────────────────────────────────
	"stussy": {
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "5500-9000",
		PriceByCategory: map[string]string{
			"худи": "6500-9500", "толстовка": "6500-9500", "футболка": "3500-5500",
			"лонгслив": "4500-6500", "рубашка": "7000-11000", "куртка": "12000-22000",
			"штаны": "6500-9500", "шорты": "4500-7000", "кепка": "3500-5500",
			"шапка": "3000-4500", "сумка": "4500-7500",
		},
	},
	"supreme": {
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "12000-22000",
		PriceByCategory: map[string]string{
			"худи": "18000-35000", "толстовка": "18000-35000", "футболка": "6500-12000",
			"кепка": "5500-9000", "шапка": "4500-7000", "рубашка": "10000-18000",
			"куртка": "25000-50000", "штаны": "12000-22000", "шорты": "8500-14000",
			"кроссовки": "25000-45000", "сумка": "8000-15000",
		},
	},
	"palace": {
		ShopsOriginal: streetwearShops, Market: "Europe", DefaultPrice: "8500-14000",
		PriceByCategory: map[string]string{
			"худи": "12000-22000", "толстовка": "12000-22000", "футболка": "5500-9500",
			"кепка": "4500-7000", "шапка": "3500-5500", "рубашка": "9000-15000",
			"куртка": "18000-32000", "штаны": "9000-15000", "шорты": "6500-10000",
		},
	},
	"bape":          bapeInfo,
	"abathingape":   bapeInfo,
	"huf":           hufInfo,
	"kith":          kithInfo,
	"corteiz":       corteizInfo,
	"crtz":          corteizInfo,
	"trapstar":      trapstarInfo,
	"fearofgod":     fearOfGodInfo,
	"essentials":    fearOfGodInfo,
	"fog":           fearOfGodInfo,
	"drewhouse":     drewInfo,
	"drew":          drewInfo,
	"antisocialsocialclub": asscInfo,
	"assc":          asscInfo,
	"patta":         pattaInfo,
	"aimeleondore":  aldInfo,
	"ald":           aldInfo,
	"awakeny":       awakeInfo,
	"awake":         awakeInfo,
	"pleasures":     pleasuresInfo,
	"cactusplantfleamarket": cpfmInfo,
	"cpfm":          cpfmInfo,

	// ─── LUXURY STREETWEAR ───────────────────────────────────────
	"offwhite":      offWhiteInfo,
	"rhude":         rhudeInfo,
	"chromehearts":  chromeInfo,
	"amiri":         amiriInfo,
	"vetements":     vetementsInfo,
	"heronpreston":  heronInfo,
	"marceloburlon": marceloInfo,
	"acoldwall":     acwInfo,
	"acw":           acwInfo,
	"y3":            y3Info,

	// ─── LUXURY ──────────────────────────────────────────────────
	"balenciaga":     balenciagaInfo,
	"rickowens":      rickInfo,
	"drkshdw":        rickInfo,
	"maisonmargiela": margielaInfo,
	"margiela":       margielaInfo,
	"mm6":            margielaInfo,
	"commedesgarcons": cdgInfo,
	"cdg":            cdgInfo,
	"sacai":          sacaiInfo,
	"acnestudios":    acneInfo,
	"acne":           acneInfo,
	"jacquemus":      jacquemusInfo,
	"loewe":          loeweInfo,
	"gucci":          gucciInfo,
	"prada":          pradaInfo,
	"louisvuitton":   lvInfo,
	"lv":             lvInfo,
	"dior":           diorInfo,
	"burberry":       burberryInfo,
	"moncler":        monclerInfo,
	"canadagoose":    canadaInfo,

	// ─── ITALIAN SPORT ───────────────────────────────────────────
	"stoneisland":    stoneInfo,
	"cpcompany":      cpInfo,
	"cp":             cpInfo,

	// ─── WORKWEAR ────────────────────────────────────────────────
	"carharttwip":    carharttInfo,
	"carhartt":       carharttInfo,
	"dickies":        dickiesInfo,
	"levis":          levisInfo,

	// ─── JAPANESE ────────────────────────────────────────────────
	"neighborhood":   neighborhoodInfo,
	"nbhd":           neighborhoodInfo,
	"visvim":         visvimInfo,
	"wtaps":          wtapsInfo,
	"undercover":     undercoverInfo,
	"humanmade":      humanMadeInfo,
	"kapital":        kapitalInfo,
	"junyawatanabe":  junyaInfo,
	"junya":          junyaInfo,

	// ─── OUTDOOR ─────────────────────────────────────────────────
	"thenorthface":   tnfInfo,
	"northface":      tnfInfo,
	"tnf":            tnfInfo,
	"patagonia":      patagoniaInfo,
	"arcteryx":       arcInfo,
	"salomon":        salomonInfo,
	"columbia":       columbiaInfo,
	"gramicci":       gramicciInfo,
	"snowpeak":       snowPeakInfo,
	"marmot":         marmotInfo,
	"mammut":         mammutInfo,

	// ─── SPORT ───────────────────────────────────────────────────
	"nike":           nikeInfo,
	"adidas":         adidasInfo,
	"jordan":         jordanInfo,
	"airjordan":      jordanInfo,
	"newbalance":     nbInfo,
	"asics":          asicsInfo,
	"puma":           pumaInfo,
	"reebok":         reebokInfo,
	"converse":       converseInfo,
	"vans":           vansInfo,
	"onitsukatiger":  onitsukaInfo,
	"onitsuka":       onitsukaInfo,

	// ─── COLLAB / CELEB ──────────────────────────────────────────
	"yeezy":          yeezyInfo,
	"travisscott":    travisInfo,
	"cactusjack":     travisInfo,

	// ─── RUSSIAN / CIS ───────────────────────────────────────────
	"юность":         yunostInfo,
	"yunost":         yunostInfo,
	"volchok":        volchokInfo,
	"волчок":         volchokInfo,
	"anteater":       anteaterInfo,
	"codered":        coderedInfo,
	"sputnik1985":    sputnikInfo,
	"sputnik":        sputnikInfo,
	"outlawmoscow":   outlawInfo,
	"outlaw":         outlawInfo,
	"кошмар":         koshmarInfo,
	"koshmar":        koshmarInfo,

	// ─── MASS ────────────────────────────────────────────────────
	"zara":           zaraInfo,
	"hm":             hmInfo,
	"uniqlo":         uniqloInfo,
	"pullandbear":    pullbearInfo,
	"pullbear":       pullbearInfo,
	"bershka":        bershkaInfo,
}

// ─── Shared BrandInfo vars (для алиасов) ───────────────────────────
var (
	bapeInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "Japan", DefaultPrice: "14000-25000",
		PriceByCategory: map[string]string{
			"худи": "28000-55000", "толстовка": "22000-40000", "футболка": "8500-16000",
			"кепка": "6500-10000", "шапка": "5500-8500", "рубашка": "12000-22000",
			"куртка": "35000-65000", "штаны": "14000-25000", "шорты": "9000-15000",
			"кроссовки": "18000-32000",
		},
	}
	hufInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "4500-7500",
		PriceByCategory: map[string]string{
			"худи": "5500-9000", "футболка": "3000-5000", "кепка": "3000-4500",
			"шапка": "2500-4000",
		},
	}
	kithInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "9000-15000",
		PriceByCategory: map[string]string{
			"худи": "12000-22000", "футболка": "6500-11000", "кепка": "4500-7000",
			"куртка": "18000-32000",
		},
	}
	corteizInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "Europe", DefaultPrice: "11000-18000",
		PriceByCategory: map[string]string{
			"худи": "12000-22000", "футболка": "7500-13000", "куртка": "22000-40000",
			"штаны": "14000-25000", "кепка": "5500-8500",
		},
	}
	trapstarInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "Europe", DefaultPrice: "11000-18000",
		PriceByCategory: map[string]string{
			"худи": "13000-22000", "футболка": "7500-12000", "куртка": "22000-40000",
			"штаны": "13000-22000",
		},
	}
	fearOfGodInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "8500-13000",
		PriceByCategory: map[string]string{
			"худи": "9000-15000", "толстовка": "9000-15000", "футболка": "4500-8000",
			"штаны": "9000-14000", "шорты": "7000-11000", "куртка": "14000-24000",
		},
	}
	drewInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "9500-15000",
		PriceByCategory: map[string]string{
			"худи": "14000-22000", "футболка": "6500-10000", "кепка": "4500-7000",
		},
	}
	asscInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "6000-10000",
		PriceByCategory: map[string]string{
			"худи": "7000-12000", "футболка": "4000-7000",
		},
	}
	pattaInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "Europe", DefaultPrice: "9000-15000",
		PriceByCategory: map[string]string{
			"худи": "12000-22000", "футболка": "5500-9500",
		},
	}
	aldInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "14000-24000",
		PriceByCategory: map[string]string{
			"худи": "18000-30000", "футболка": "8500-14000", "кепка": "5500-9000",
		},
	}
	awakeInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "8500-14000",
		PriceByCategory: map[string]string{
			"футболка": "5500-9000", "худи": "11000-18000",
		},
	}
	pleasuresInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "7500-13000",
		PriceByCategory: map[string]string{
			"футболка": "5500-9000", "худи": "11000-17000",
		},
	}
	cpfmInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "14000-24000",
		PriceByCategory: map[string]string{
			"футболка": "9000-15000", "худи": "18000-30000",
		},
	}

	offWhiteInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "USA", DefaultPrice: "35000-65000",
		PriceByCategory: map[string]string{
			"худи": "45000-85000", "футболка": "25000-45000", "кроссовки": "35000-65000",
			"куртка": "65000-120000",
		},
	}
	rhudeInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "USA", DefaultPrice: "22000-35000",
		PriceByCategory: map[string]string{
			"худи": "28000-45000", "футболка": "15000-25000", "шорты": "14000-22000",
		},
	}
	chromeInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "USA", DefaultPrice: "50000-100000",
		PriceByCategory: map[string]string{
			"футболка": "35000-70000", "худи": "80000-180000", "кепка": "25000-45000",
		},
	}
	amiriInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "USA", DefaultPrice: "45000-80000",
		PriceByCategory: map[string]string{
			"футболка": "30000-55000", "джинсы": "65000-120000", "худи": "40000-70000",
			"кроссовки": "60000-110000",
		},
	}
	vetementsInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "25000-45000",
		PriceByCategory: map[string]string{
			"худи": "35000-65000", "футболка": "16000-28000",
		},
	}
	heronInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "USA", DefaultPrice: "18000-30000",
		PriceByCategory: map[string]string{
			"футболка": "12000-20000", "худи": "22000-38000",
		},
	}
	marceloInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "14000-24000",
		PriceByCategory: map[string]string{
			"футболка": "10000-16000", "худи": "18000-30000",
		},
	}
	acwInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "16000-28000",
		PriceByCategory: map[string]string{
			"футболка": "12000-20000",
		},
	}
	y3Info = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Japan", DefaultPrice: "18000-30000",
		PriceByCategory: map[string]string{
			"кроссовки": "22000-40000", "толстовка": "22000-35000",
		},
	}

	balenciagaInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "65000-130000",
		PriceByCategory: map[string]string{
			"футболка": "35000-65000", "худи": "80000-180000",
			"кроссовки": "50000-150000", "куртка": "120000-280000",
		},
	}
	rickInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "USA", DefaultPrice: "35000-70000",
		PriceByCategory: map[string]string{
			"футболка": "20000-35000", "толстовка": "35000-65000",
			"куртка": "75000-150000", "кроссовки": "50000-100000",
		},
	}
	margielaInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "35000-65000",
		PriceByCategory: map[string]string{
			"футболка": "25000-45000", "кроссовки": "50000-95000",
			"куртка": "50000-100000",
		},
	}
	cdgInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Japan", DefaultPrice: "12000-22000",
		PriceByCategory: map[string]string{
			"футболка": "9000-15000", "толстовка": "18000-30000",
			"кроссовки": "12000-18000",
		},
	}
	sacaiInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Japan", DefaultPrice: "30000-55000",
		PriceByCategory: map[string]string{
			"куртка": "50000-110000", "футболка": "18000-30000",
			"кроссовки": "25000-45000",
		},
	}
	acneInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "18000-30000",
		PriceByCategory: map[string]string{
			"футболка": "12000-18000", "толстовка": "22000-38000",
			"куртка": "30000-55000", "джинсы": "18000-30000",
		},
	}
	jacquemusInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "22000-38000",
		PriceByCategory: map[string]string{
			"футболка": "14000-22000", "рубашка": "18000-28000",
			"сумка": "30000-65000",
		},
	}
	loeweInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "45000-85000",
		PriceByCategory: map[string]string{
			"футболка": "35000-55000", "сумка": "80000-180000",
		},
	}
	gucciInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "80000-150000",
		PriceByCategory: map[string]string{
			"футболка": "50000-95000", "кроссовки": "80000-150000",
			"сумка": "150000-350000",
		},
	}
	pradaInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "65000-130000",
		PriceByCategory: map[string]string{
			"футболка": "45000-80000", "кроссовки": "75000-140000",
			"куртка": "120000-250000",
		},
	}
	lvInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "80000-150000",
		PriceByCategory: map[string]string{
			"футболка": "55000-95000", "кроссовки": "100000-180000",
			"сумка": "180000-400000",
		},
	}
	diorInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "75000-140000",
		PriceByCategory: map[string]string{
			"футболка": "55000-95000", "кроссовки": "85000-160000",
		},
	}
	burberryInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "45000-85000",
		PriceByCategory: map[string]string{
			"футболка": "25000-45000", "куртка": "95000-180000",
		},
	}
	monclerInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "65000-130000",
		PriceByCategory: map[string]string{
			"пуховик": "95000-220000", "куртка": "65000-150000",
			"футболка": "20000-35000",
		},
	}
	canadaInfo = BrandInfo{
		ShopsOriginal: luxuryShops, Market: "Europe", DefaultPrice: "75000-140000",
		PriceByCategory: map[string]string{
			"пуховик": "95000-180000", "куртка": "65000-120000",
		},
	}

	stoneInfo = BrandInfo{
		ShopsOriginal: outdoorShops, Market: "Europe", DefaultPrice: "22000-42000",
		PriceByCategory: map[string]string{
			"толстовка": "22000-40000", "худи": "22000-42000",
			"футболка": "9000-15000", "куртка": "40000-90000",
			"штаны": "18000-32000", "шапка": "6500-11000",
		},
	}
	cpInfo = BrandInfo{
		ShopsOriginal: outdoorShops, Market: "Europe", DefaultPrice: "18000-30000",
		PriceByCategory: map[string]string{
			"куртка": "35000-80000", "толстовка": "18000-30000",
			"футболка": "7000-13000", "штаны": "15000-25000",
		},
	}

	carharttInfo = BrandInfo{
		ShopsOriginal: workwearShops, Market: "USA", DefaultPrice: "7000-12000",
		PriceByCategory: map[string]string{
			"худи": "7500-13000", "толстовка": "7500-13000", "футболка": "3500-6000",
			"рубашка": "7000-12000", "штаны": "7500-13000", "шорты": "5500-9000",
			"куртка": "18000-32000", "кепка": "3500-5500", "шапка": "2500-4500",
			"сумка": "5500-9500",
		},
	}
	dickiesInfo = BrandInfo{
		ShopsOriginal: workwearShops, Market: "USA", DefaultPrice: "4500-7500",
		PriceByCategory: map[string]string{
			"штаны": "4500-7500", "куртка": "7500-13000", "футболка": "2500-4500",
		},
	}
	levisInfo = BrandInfo{
		ShopsOriginal: workwearShops, Market: "USA", DefaultPrice: "5500-9000",
		PriceByCategory: map[string]string{
			"джинсы": "6500-11000", "куртка": "8500-14000", "футболка": "2500-4500",
		},
	}

	neighborhoodInfo = BrandInfo{
		ShopsOriginal: japaneseShops, Market: "Japan", DefaultPrice: "15000-25000",
		PriceByCategory: map[string]string{
			"толстовка": "18000-32000", "футболка": "8000-13000",
			"куртка": "30000-55000",
		},
	}
	visvimInfo = BrandInfo{
		ShopsOriginal: japaneseShops, Market: "Japan", DefaultPrice: "30000-55000",
		PriceByCategory: map[string]string{
			"кроссовки": "35000-65000", "куртка": "65000-130000",
			"футболка": "12000-22000",
		},
	}
	wtapsInfo = BrandInfo{
		ShopsOriginal: japaneseShops, Market: "Japan", DefaultPrice: "14000-25000",
		PriceByCategory: map[string]string{
			"толстовка": "18000-30000", "футболка": "9000-14000",
			"куртка": "30000-55000", "шапка": "6500-10000",
		},
	}
	undercoverInfo = BrandInfo{
		ShopsOriginal: japaneseShops, Market: "Japan", DefaultPrice: "22000-38000",
		PriceByCategory: map[string]string{
			"футболка": "12000-20000", "толстовка": "22000-40000",
			"куртка": "50000-95000",
		},
	}
	humanMadeInfo = BrandInfo{
		ShopsOriginal: japaneseShops, Market: "Japan", DefaultPrice: "12000-20000",
		PriceByCategory: map[string]string{
			"футболка": "9000-14000", "толстовка": "18000-30000",
			"кепка": "6500-10000",
		},
	}
	kapitalInfo = BrandInfo{
		ShopsOriginal: japaneseShops, Market: "Japan", DefaultPrice: "18000-30000",
		PriceByCategory: map[string]string{
			"футболка": "12000-22000", "толстовка": "22000-38000",
			"штаны": "25000-45000",
		},
	}
	junyaInfo = BrandInfo{
		ShopsOriginal: japaneseShops, Market: "Japan", DefaultPrice: "25000-45000",
		PriceByCategory: map[string]string{
			"куртка": "35000-65000",
		},
	}

	tnfInfo = BrandInfo{
		ShopsOriginal: outdoorShops, Market: "USA", DefaultPrice: "9000-15000",
		PriceByCategory: map[string]string{
			"пуховик": "25000-45000", "куртка": "15000-25000",
			"толстовка": "8500-14000", "худи": "8500-14000",
			"футболка": "3000-5500", "кепка": "3000-4500",
			"сумка": "5500-9500", "ветровка": "12000-22000",
		},
	}
	patagoniaInfo = BrandInfo{
		ShopsOriginal: outdoorShops, Market: "USA", DefaultPrice: "11000-18000",
		PriceByCategory: map[string]string{
			"толстовка": "12000-20000", "худи": "9000-15000",
			"футболка": "4500-7500", "куртка": "18000-35000",
		},
	}
	arcInfo = BrandInfo{
		ShopsOriginal: outdoorShops, Market: "Europe", DefaultPrice: "35000-65000",
		PriceByCategory: map[string]string{
			"куртка": "50000-95000", "толстовка": "35000-55000",
			"футболка": "7500-13000",
		},
	}
	salomonInfo = BrandInfo{
		ShopsOriginal: outdoorShops, Market: "Europe", DefaultPrice: "18000-30000",
		PriceByCategory: map[string]string{
			"кроссовки": "18000-28000",
		},
	}
	columbiaInfo = BrandInfo{
		ShopsOriginal: outdoorShops, Market: "USA", DefaultPrice: "7500-13000",
		PriceByCategory: map[string]string{
			"куртка": "9000-18000", "толстовка": "6500-11000",
		},
	}
	gramicciInfo = BrandInfo{
		ShopsOriginal: outdoorShops, Market: "USA", DefaultPrice: "7500-13000",
		PriceByCategory: map[string]string{
			"штаны": "8500-14000", "шорты": "6000-10000",
		},
	}
	snowPeakInfo = BrandInfo{
		ShopsOriginal: outdoorShops, Market: "Japan", DefaultPrice: "25000-45000",
		PriceByCategory: map[string]string{
			"куртка": "35000-65000",
		},
	}
	marmotInfo = BrandInfo{
		ShopsOriginal: outdoorShops, Market: "USA", DefaultPrice: "11000-20000",
		PriceByCategory: map[string]string{
			"куртка": "15000-28000", "толстовка": "8000-14000",
		},
	}
	mammutInfo = BrandInfo{
		ShopsOriginal: outdoorShops, Market: "Europe", DefaultPrice: "20000-35000",
		PriceByCategory: map[string]string{
			"куртка": "25000-50000",
		},
	}

	nikeInfo = BrandInfo{
		ShopsOriginal: sportShops, Market: "USA", DefaultPrice: "7500-13000",
		PriceByCategory: map[string]string{
			"кроссовки": "9500-16000", "толстовка": "12000-18000",
			"худи": "6500-11000", "футболка": "3000-5500",
			"штаны": "7000-12000", "шорты": "3500-6000",
			"кепка": "2500-4500", "сумка": "3500-6500",
			"куртка": "12000-22000", "ветровка": "9000-15000",
		},
	}
	adidasInfo = BrandInfo{
		ShopsOriginal: sportShops, Market: "Europe", DefaultPrice: "7000-12000",
		PriceByCategory: map[string]string{
			"кроссовки": "9000-15000", "футболка": "3000-5500",
			"толстовка": "6500-11000", "худи": "6500-11000",
			"штаны": "6500-11000", "шорты": "3500-6000",
		},
	}
	jordanInfo = BrandInfo{
		ShopsOriginal: sportShops, Market: "USA", DefaultPrice: "9000-15000",
		PriceByCategory: map[string]string{
			"кроссовки": "14000-25000", "толстовка": "8500-13000",
			"футболка": "4000-6500", "штаны": "7500-12000",
		},
	}
	nbInfo = BrandInfo{
		ShopsOriginal: sportShops, Market: "USA", DefaultPrice: "9000-15000",
		PriceByCategory: map[string]string{
			"кроссовки": "11000-18000", "толстовка": "6500-11000",
			"футболка": "3000-5500",
		},
	}
	asicsInfo = BrandInfo{
		ShopsOriginal: sportShops, Market: "Japan", DefaultPrice: "9000-15000",
		PriceByCategory: map[string]string{
			"кроссовки": "9500-16000",
		},
	}
	pumaInfo = BrandInfo{
		ShopsOriginal: sportShops, Market: "Europe", DefaultPrice: "5500-9500",
		PriceByCategory: map[string]string{
			"кроссовки": "6500-12000", "футболка": "2500-4500",
		},
	}
	reebokInfo = BrandInfo{
		ShopsOriginal: sportShops, Market: "USA", DefaultPrice: "5500-9000",
		PriceByCategory: map[string]string{
			"кроссовки": "6500-11000",
		},
	}
	converseInfo = BrandInfo{
		ShopsOriginal: sportShops, Market: "USA", DefaultPrice: "6000-10000",
		PriceByCategory: map[string]string{
			"кроссовки": "6500-11000",
		},
	}
	vansInfo = BrandInfo{
		ShopsOriginal: sportShops, Market: "USA", DefaultPrice: "6000-10000",
		PriceByCategory: map[string]string{
			"кроссовки": "5500-9500",
		},
	}
	onitsukaInfo = BrandInfo{
		ShopsOriginal: sportShops, Market: "Japan", DefaultPrice: "7500-13000",
		PriceByCategory: map[string]string{
			"кроссовки": "7500-13000",
		},
	}

	yeezyInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "14000-25000",
		PriceByCategory: map[string]string{
			"худи": "18000-32000", "футболка": "9000-14000",
			"кроссовки": "22000-40000",
		},
	}
	travisInfo = BrandInfo{
		ShopsOriginal: streetwearShops, Market: "USA", DefaultPrice: "18000-30000",
		PriceByCategory: map[string]string{
			"футболка": "8500-15000", "худи": "18000-30000",
			"кроссовки": "35000-90000",
		},
	}

	yunostInfo = BrandInfo{
		ShopsOriginal: russianShops, Market: "Russia", DefaultPrice: "3500-6000",
		PriceByCategory: map[string]string{
			"худи": "4500-7500", "футболка": "2200-3800",
		},
	}
	volchokInfo = BrandInfo{
		ShopsOriginal: russianShops, Market: "Russia", DefaultPrice: "4000-7000",
		PriceByCategory: map[string]string{
			"худи": "5000-8500", "футболка": "2500-4500",
		},
	}
	anteaterInfo = BrandInfo{
		ShopsOriginal: russianShops, Market: "Russia", DefaultPrice: "3000-5000",
		PriceByCategory: map[string]string{
			"худи": "3500-6000", "футболка": "1800-3200",
		},
	}
	coderedInfo = BrandInfo{
		ShopsOriginal: russianShops, Market: "Russia", DefaultPrice: "4000-7000",
		PriceByCategory: map[string]string{
			"худи": "4500-8000", "куртка": "8000-14000", "футболка": "2200-3800",
		},
	}
	sputnikInfo = BrandInfo{
		ShopsOriginal: russianShops, Market: "Russia", DefaultPrice: "2500-4500",
		PriceByCategory: map[string]string{
			"футболка": "2000-3500",
		},
	}
	outlawInfo = BrandInfo{
		ShopsOriginal: russianShops, Market: "Russia", DefaultPrice: "9000-15000",
		PriceByCategory: map[string]string{
			"футболка": "6500-11000", "худи": "12000-22000",
		},
	}
	koshmarInfo = BrandInfo{
		ShopsOriginal: russianShops, Market: "Russia", DefaultPrice: "3500-6500",
	}

	zaraInfo = BrandInfo{
		ShopsOriginal: massShops, Market: "Mass-market", DefaultPrice: "2500-5000",
		PriceByCategory: map[string]string{
			"футболка": "1500-2800", "худи": "2500-5000", "куртка": "5500-12000",
			"джинсы": "3500-6500", "штаны": "3000-5500",
		},
	}
	hmInfo = BrandInfo{
		ShopsOriginal: massShops, Market: "Mass-market", DefaultPrice: "1500-3000",
		PriceByCategory: map[string]string{
			"футболка": "800-1500", "худи": "1800-3500",
		},
	}
	uniqloInfo = BrandInfo{
		ShopsOriginal: massShops, Market: "Mass-market", DefaultPrice: "2500-4500",
		PriceByCategory: map[string]string{
			"футболка": "1500-2500", "худи": "3500-6000",
			"толстовка": "3500-6000", "рубашка": "2500-4500",
		},
	}
	pullbearInfo = BrandInfo{
		ShopsOriginal: massShops, Market: "Mass-market", DefaultPrice: "2000-3800",
		PriceByCategory: map[string]string{
			"футболка": "1200-2500", "худи": "2500-4500",
		},
	}
	bershkaInfo = BrandInfo{
		ShopsOriginal: massShops, Market: "Mass-market", DefaultPrice: "2000-3800",
		PriceByCategory: map[string]string{
			"футболка": "1200-2500",
		},
	}
)

// tierShops — fallback магазины для брендов вне каталога, по стилю из ответа модели.
var tierShops = map[string][]string{
	"streetwear": streetwearShops,
	"luxury":     luxuryShops,
	"sport":      sportShops,
	"outdoor":    outdoorShops,
	"workwear":   workwearShops,
	"casual":     massShops,
}

// ─── Normalization helpers ─────────────────────────────────────────

// normalizeBrand приводит вход к ключу каталога: lowercase, без пробелов,
// без пунктуации, диакритика заменена на ASCII (Stüssy → stussy).
// Кириллица сохраняется (Юность → юность).
func normalizeBrand(b string) string {
	b = strings.ToLower(strings.TrimSpace(b))
	var sb strings.Builder
	for _, r := range b {
		switch r {
		case 'ü', 'ù', 'ú', 'û':
			sb.WriteRune('u')
		case 'é', 'è', 'ê', 'ë':
			sb.WriteRune('e')
		case 'ô', 'ò', 'ó', 'ö':
			sb.WriteRune('o')
		case 'à', 'â', 'á', 'ä':
			sb.WriteRune('a')
		case 'í', 'ï', 'î', 'ì':
			sb.WriteRune('i')
		case 'ñ':
			sb.WriteRune('n')
		case 'ç':
			sb.WriteRune('c')
		case ' ', '-', '.', '\'', '_', '/', '×', '&':
			// skip разделители и амперсанд (H&M → hm)
		default:
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') ||
				(r >= 'а' && r <= 'я') || r == 'ё' {
				sb.WriteRune(r)
			}
		}
	}
	return sb.String()
}

// normalizeCategory приводит категорию из модели к каноническому ключу.
// Модель может писать "hoodie"/"толстовка с капюшоном"/"sneakers" — мапим всё в
// 16 канонических категорий, которые есть в каталоге и dupePriceByCategory.
func normalizeCategory(c string) string {
	c = strings.ToLower(strings.TrimSpace(c))
	switch c {
	case "hoodie", "толстовка с капюшоном":
		return "худи"
	case "sweatshirt", "свитшот", "кофта", "crewneck":
		return "толстовка"
	case "tee", "t-shirt", "tshirt", "майка":
		return "футболка"
	case "longsleeve", "long sleeve", "лонгслив":
		return "лонгслив"
	case "shirt", "сорочка":
		return "рубашка"
	case "jacket", "парка", "пальто", "пиджак":
		return "куртка"
	case "windbreaker", "виндбрейкер":
		return "ветровка"
	case "puffer", "puffa", "пуффер":
		return "пуховик"
	case "pants", "брюки", "карго", "трикотажные штаны", "джоггеры":
		return "штаны"
	case "jeans", "denim":
		return "джинсы"
	case "shorts":
		return "шорты"
	case "sneakers", "sneaker", "кеды":
		return "кроссовки"
	case "boots", "сапоги":
		return "ботинки"
	case "cap", "бейсболка", "snapback":
		return "кепка"
	case "beanie", "вязаная шапка":
		return "шапка"
	case "bag", "рюкзак", "tote":
		return "сумка"
	}
	return c
}

// tierFromStyle мапит style-поле модели (streetwear/luxury/...) на ключ tierShops.
func tierFromStyle(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "streetwear", "street", "urban":
		return "streetwear"
	case "luxury", "premium", "designer":
		return "luxury"
	case "sport", "sportswear", "athletic":
		return "sport"
	case "outdoor", "techwear":
		return "outdoor"
	case "workwear":
		return "workwear"
	default:
		return "casual"
	}
}

// ─── Public API ────────────────────────────────────────────────────

// IsInCatalog true если бренд есть в нашем справочнике. Используется в
// runVision: для catalog-брендов с conf ≥ 50 можно скипнуть Opus retry —
// модель уже определила знакомый бренд достаточно уверенно, второй проход
// статистически не улучшит, только потратит 10-15с и токены.
func IsInCatalog(brand string) bool {
	if brand == "" || strings.EqualFold(brand, "unknown") {
		return false
	}
	_, ok := brandCatalog[normalizeBrand(brand)]
	return ok
}

// EnrichResult заполняет в VisionResult магазины/цены/маркет из статического
// каталога. Вызывать ПОСЛЕ Vision-вызовов и до BackfillLegacy.
//
// Стратегия:
//   - ShopsDupe всегда [Wildberries, Ozon, Avito] (если пустые).
//   - PriceDupeRub — из dupePriceByCategory по нормализованной категории.
//   - Если бренд найден в каталоге: подставляем ShopsOriginal, Market,
//     PriceOriginalRub (по категории либо DefaultPrice).
//   - Если бренда нет в каталоге, но он не "unknown": берём магазины из
//     tierShops по style (streetwear/luxury/...).
//
// Не перезатираем непустые поля — если модель что-то всё-таки прислала
// (legacy кейс, retry со старым промптом), уважаем её ответ.
func EnrichResult(r *model.VisionResult) {
	if r == nil {
		return
	}

	cat := normalizeCategory(r.Category)

	if len(r.ShopsDupe) == 0 {
		r.ShopsDupe = dupeShops
	}
	if r.PriceDupeRub == "" {
		if p, ok := dupePriceByCategory[cat]; ok {
			r.PriceDupeRub = p
		}
	}

	brandKey := normalizeBrand(r.Brand)
	if info, ok := brandCatalog[brandKey]; ok {
		if len(r.ShopsOriginal) == 0 {
			r.ShopsOriginal = info.ShopsOriginal
		}
		if r.PriceOriginalRub == "" {
			r.PriceOriginalRub = info.price(cat)
		}
		if r.Market == "" {
			r.Market = info.Market
		}
		return
	}

	// Бренд определён моделью, но его нет в каталоге — fallback по стилю.
	if r.Brand != "" && strings.ToLower(r.Brand) != "unknown" {
		tier := tierFromStyle(r.Style)
		if len(r.ShopsOriginal) == 0 {
			if shops, ok := tierShops[tier]; ok {
				r.ShopsOriginal = shops
			}
		}
	}
}
