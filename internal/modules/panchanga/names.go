package panchanga

// Name is a stable numeric identifier with its display names.
type Name struct {
	ID int    `json:"id"`
	EN string `json:"name"`
	NE string `json:"name_ne"`
}

type pair struct{ en, ne string }

var tithiNames = []pair{
	{"Pratipada", "प्रतिपदा"}, {"Dwitiya", "द्वितीया"}, {"Tritiya", "तृतीया"}, {"Chaturthi", "चतुर्थी"},
	{"Panchami", "पञ्चमी"}, {"Shashthi", "षष्ठी"}, {"Saptami", "सप्तमी"}, {"Ashtami", "अष्टमी"},
	{"Navami", "नवमी"}, {"Dashami", "दशमी"}, {"Ekadashi", "एकादशी"}, {"Dwadashi", "द्वादशी"},
	{"Trayodashi", "त्रयोदशी"}, {"Chaturdashi", "चतुर्दशी"}, {"Purnima", "पूर्णिमा"}, {"Amavasya", "औंसी"},
}

var pakshaNames = []pair{{"Shukla", "शुक्ल"}, {"Krishna", "कृष्ण"}}

var nakshatraNames = []pair{
	{"Ashwini", "अश्विनी"}, {"Bharani", "भरणी"}, {"Krittika", "कृत्तिका"}, {"Rohini", "रोहिणी"},
	{"Mrigashira", "मृगशिरा"}, {"Ardra", "आर्द्रा"}, {"Punarvasu", "पुनर्वसु"}, {"Pushya", "पुष्य"},
	{"Ashlesha", "अश्लेषा"}, {"Magha", "मघा"}, {"Purva Phalguni", "पूर्वाफाल्गुनी"},
	{"Uttara Phalguni", "उत्तराफाल्गुनी"}, {"Hasta", "हस्त"}, {"Chitra", "चित्रा"}, {"Swati", "स्वाती"},
	{"Vishakha", "विशाखा"}, {"Anuradha", "अनुराधा"}, {"Jyeshtha", "ज्येष्ठा"}, {"Mula", "मूल"},
	{"Purva Ashadha", "पूर्वाषाढा"}, {"Uttara Ashadha", "उत्तराषाढा"}, {"Shravana", "श्रवण"},
	{"Dhanishtha", "धनिष्ठा"}, {"Shatabhisha", "शतभिषा"}, {"Purva Bhadrapada", "पूर्वभाद्रपदा"},
	{"Uttara Bhadrapada", "उत्तरभाद्रपदा"}, {"Revati", "रेवती"},
}

var yogaNames = []pair{
	{"Vishkambha", "विष्कम्भ"}, {"Priti", "प्रीति"}, {"Ayushman", "आयुष्मान्"}, {"Saubhagya", "सौभाग्य"},
	{"Shobhana", "शोभन"}, {"Atiganda", "अतिगण्ड"}, {"Sukarma", "सुकर्मा"}, {"Dhriti", "धृति"},
	{"Shula", "शूल"}, {"Ganda", "गण्ड"}, {"Vriddhi", "वृद्धि"}, {"Dhruva", "ध्रुव"},
	{"Vyaghata", "व्याघात"}, {"Harshana", "हर्षण"}, {"Vajra", "वज्र"}, {"Siddhi", "सिद्धि"},
	{"Vyatipata", "व्यतीपात"}, {"Variyan", "वरीयान्"}, {"Parigha", "परिघ"}, {"Shiva", "शिव"},
	{"Siddha", "सिद्ध"}, {"Sadhya", "साध्य"}, {"Shubha", "शुभ"}, {"Shukla", "शुक्ल"},
	{"Brahma", "ब्रह्म"}, {"Indra", "इन्द्र"}, {"Vaidhriti", "वैधृति"},
}

var karanaNames = []pair{
	{"Bava", "बव"}, {"Balava", "बालव"}, {"Kaulava", "कौलव"}, {"Taitila", "तैतिल"},
	{"Gara", "गर"}, {"Vanija", "वणिज"}, {"Vishti", "विष्टि"},
	{"Shakuni", "शकुनि"}, {"Chatushpada", "चतुष्पद"}, {"Naga", "नाग"}, {"Kimstughna", "किंस्तुघ्न"},
}

var rashiNames = []pair{
	{"Mesha", "मेष"}, {"Vrishabha", "वृष"}, {"Mithuna", "मिथुन"}, {"Karka", "कर्कट"},
	{"Simha", "सिंह"}, {"Kanya", "कन्या"}, {"Tula", "तुला"}, {"Vrishchika", "वृश्चिक"},
	{"Dhanu", "धनु"}, {"Makara", "मकर"}, {"Kumbha", "कुम्भ"}, {"Meena", "मीन"},
}

// varaNames is indexed by time.Weekday.
var varaNames = []pair{
	{"Ravivara", "आइतबार"}, {"Somavara", "सोमबार"}, {"Mangalavara", "मंगलबार"}, {"Budhavara", "बुधबार"},
	{"Guruvara", "बिहीबार"}, {"Shukravara", "शुक्रबार"}, {"Shanivara", "शनिबार"},
}

// named returns the 1-based entry id of a table.
func named(table []pair, id int) Name { return Name{id, table[id-1].en, table[id-1].ne} }
