package festivals

// when is the time of day a festival's tithi must be in force.
type when int

const (
	sunrise  when = iota // udaya tithi
	midday               // halfway between sunrise and sunset
	evening              // one hour after sunset
	midnight             // halfway between sunset and the next sunrise
)

// Lunar months are amanta: 1 is Chaitra. A dark-fortnight festival therefore
// sits one month earlier than in purnimanta naming.
const (
	chaitra = iota + 1
	vaishakha
	jyeshtha
	ashadha
	shravana
	bhadrapada
	ashwina
	kartika
	margashirsha
	pausha
	magha
	phalguna
)

func shukla(n int) int  { return n }
func krishna(n int) int { return n + 15 }

const amavasya = 30

type lunarRule struct {
	id, en, ne   string
	month, tithi int
	when         when
	adhik        bool // observed only in an extra month
	offset       int  // days after the day the tithi selects
	later        bool // if in force on two days at that time, take the second
}

var lunarRules = []lunarRule{
	{id: "chaite_dashain", en: "Chaite Dashain", ne: "चैते दशैं", month: chaitra, tithi: shukla(8)},
	{id: "ram_navami", en: "Ram Navami", ne: "राम नवमी", month: chaitra, tithi: shukla(9), when: midday},
	{id: "mothers_day", en: "Mata Tirtha Aunsi", ne: "मातातीर्थ औंसी", month: chaitra, tithi: amavasya},
	{id: "akshaya_tritiya", en: "Akshaya Tritiya", ne: "अक्षय तृतीया", month: vaishakha, tithi: shukla(3)},
	{id: "buddha_jayanti", en: "Buddha Jayanti", ne: "बुद्ध जयन्ती", month: vaishakha, tithi: shukla(15)},
	{id: "guru_purnima", en: "Guru Purnima", ne: "गुरु पूर्णिमा", month: ashadha, tithi: shukla(15)},
	{id: "nag_panchami", en: "Nag Panchami", ne: "नाग पञ्चमी", month: shravana, tithi: shukla(5)},
	{id: "janai_purnima", en: "Janai Purnima", ne: "जनै पूर्णिमा", month: shravana, tithi: shukla(15)},
	{id: "gai_jatra", en: "Gai Jatra", ne: "गाईजात्रा", month: shravana, tithi: krishna(1)},
	{id: "krishna_janmashtami", en: "Krishna Janmashtami", ne: "श्रीकृष्ण जन्माष्टमी", month: shravana, tithi: krishna(8), when: midnight},
	{id: "kushe_aunsi", en: "Kushe Aunsi", ne: "कुशे औंसी", month: shravana, tithi: amavasya},
	{id: "haritalika_teej", en: "Haritalika Teej", ne: "हरितालिका तीज", month: bhadrapada, tithi: shukla(3)},
	{id: "rishi_panchami", en: "Rishi Panchami", ne: "ऋषि पञ्चमी", month: bhadrapada, tithi: shukla(5), when: midday},
	{id: "indra_jatra", en: "Indra Jatra", ne: "इन्द्रजात्रा", month: bhadrapada, tithi: shukla(14)},
	{id: "ghatasthapana", en: "Ghatasthapana", ne: "घटस्थापना", month: ashwina, tithi: shukla(1)},
	{id: "phulpati", en: "Phulpati", ne: "फूलपाती", month: ashwina, tithi: shukla(7)},
	{id: "maha_ashtami", en: "Maha Ashtami", ne: "महाअष्टमी", month: ashwina, tithi: shukla(8)},
	{id: "maha_navami", en: "Maha Navami", ne: "महानवमी", month: ashwina, tithi: shukla(9)},
	{id: "vijaya_dashami", en: "Vijaya Dashami", ne: "विजया दशमी", month: ashwina, tithi: shukla(10)},
	{id: "kojagrat_purnima", en: "Kojagrat Purnima", ne: "कोजाग्रत पूर्णिमा", month: ashwina, tithi: shukla(15), when: evening},
	{id: "kag_tihar", en: "Kag Tihar", ne: "काग तिहार", month: ashwina, tithi: krishna(13)},
	{id: "laxmi_puja", en: "Laxmi Puja", ne: "लक्ष्मी पूजा", month: ashwina, tithi: amavasya, when: evening},
	{id: "govardhan_puja", en: "Gobardhan Puja", ne: "गोवर्धन पूजा", month: kartika, tithi: shukla(1)},
	{id: "bhai_tika", en: "Bhai Tika", ne: "भाइटीका", month: kartika, tithi: shukla(2)},
	{id: "chhath", en: "Chhath Parwa", ne: "छठ पर्व", month: kartika, tithi: shukla(6), when: evening},
	{id: "vivaha_panchami", en: "Vivaha Panchami", ne: "विवाह पञ्चमी", month: margashirsha, tithi: shukla(5)},
	{id: "yomari_punhi", en: "Yomari Punhi", ne: "योमरी पुन्ही", month: margashirsha, tithi: shukla(15)},
	{id: "sonam_lhosar", en: "Sonam Lhosar", ne: "सोनाम ल्होसार", month: magha, tithi: shukla(1)},
	{id: "basant_panchami", en: "Basant Panchami", ne: "वसन्त पञ्चमी", month: magha, tithi: shukla(5)},
	{id: "maha_shivaratri", en: "Maha Shivaratri", ne: "महाशिवरात्रि", month: magha, tithi: krishna(14), when: midnight},
	{id: "gyalpo_lhosar", en: "Gyalpo Lhosar", ne: "ग्याल्पो ल्होसार", month: phalguna, tithi: shukla(1)},
	{id: "fagu_purnima", en: "Fagu Purnima", ne: "फागु पूर्णिमा", month: phalguna, tithi: shukla(15)},
	{id: "holi_pahad", en: "Holi (Pahad)", ne: "होली (पहाड)", month: phalguna, tithi: shukla(15), when: evening},
	{id: "holi_terai", en: "Holi (Terai)", ne: "होली (तराई)", month: phalguna, tithi: shukla(15), when: evening, offset: 1},
	{id: "ghode_jatra", en: "Ghode Jatra", ne: "घोडेजात्रा", month: phalguna, tithi: amavasya},

	ekadashi("Kamada", "कामदा", chaitra, shukla(11)), ekadashi("Varuthini", "वरूथिनी", chaitra, krishna(11)),
	ekadashi("Mohini", "मोहिनी", vaishakha, shukla(11)), ekadashi("Apara", "अपरा", vaishakha, krishna(11)),
	ekadashi("Nirjala", "निर्जला", jyeshtha, shukla(11)), ekadashi("Yogini", "योगिनी", jyeshtha, krishna(11)),
	ekadashi("Harishayani", "हरिशयनी", ashadha, shukla(11)), ekadashi("Kamika", "कामिका", ashadha, krishna(11)),
	ekadashi("Putrada", "पुत्रदा", shravana, shukla(11)), ekadashi("Aja", "अजा", shravana, krishna(11)),
	ekadashi("Haripariwartini", "हरिपरिवर्तिनी", bhadrapada, shukla(11)), ekadashi("Indira", "इन्दिरा", bhadrapada, krishna(11)),
	ekadashi("Papankusha", "पापाङ्कुशा", ashwina, shukla(11)), ekadashi("Rama", "रमा", ashwina, krishna(11)),
	ekadashi("Haribodhini", "हरिबोधिनी", kartika, shukla(11)), ekadashi("Utpatika", "उत्पत्तिका", kartika, krishna(11)),
	ekadashi("Mokshada", "मोक्षदा", margashirsha, shukla(11)), ekadashi("Safala", "सफला", margashirsha, krishna(11)),
	ekadashi("Putrada", "पुत्रदा", pausha, shukla(11)), ekadashi("Shattila", "षट्तिला", pausha, krishna(11)),
	ekadashi("Bhima", "भीमा", magha, shukla(11)), ekadashi("Vijaya", "विजया", magha, krishna(11)),
	ekadashi("Amalaki", "आमलकी", phalguna, shukla(11)), ekadashi("Papmochani", "पापमोचनी", phalguna, krishna(11)),
	{id: "padmini_ekadashi", en: "Padmini Ekadashi", ne: "पद्मिनी एकादशी", tithi: shukla(11), adhik: true, later: true},
	{id: "parama_ekadashi", en: "Parama Ekadashi", ne: "परमा एकादशी", tithi: krishna(11), adhik: true, later: true},
}

func ekadashi(en, ne string, month, tithi int) lunarRule {
	side := "shukla"
	if tithi > 15 {
		side = "krishna"
	}
	return lunarRule{
		id: "ekadashi_" + side + "_" + lunarSlugs[month-1], en: en + " Ekadashi", ne: ne + " एकादशी",
		month: month, tithi: tithi, later: true,
	}
}

var lunarSlugs = [12]string{"chaitra", "vaishakha", "jyeshtha", "ashadha", "shravana", "bhadrapada",
	"ashwina", "kartika", "margashirsha", "pausha", "magha", "phalguna"}

// fixedRules fall on the same BS date every year.
var fixedRules = []struct {
	id, en, ne string
	month, day int
}{
	{"new_year", "Naya Barsha", "नयाँ वर्ष", 1, 1},
	{"republic_day", "Ganatantra Diwas", "गणतन्त्र दिवस", 2, 15},
	{"constitution_day", "Sambidhan Diwas", "संविधान दिवस", 6, 3},
	{"tamu_lhosar", "Tamu Lhosar", "तमु ल्होसार", 9, 15},
	{"prithvi_jayanti", "Prithvi Jayanti", "पृथ्वी जयन्ती", 9, 27},
	{"maghe_sankranti", "Maghe Sankranti", "माघे सङ्क्रान्ति", 10, 1},
	{"democracy_day", "Prajatantra Diwas", "प्रजातन्त्र दिवस", 11, 7},
}
