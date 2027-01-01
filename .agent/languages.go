package main

// SupportedLanguages là danh sách ngôn ngữ mục tiêu viết bằng tên bản ngữ (endonyms)
var SupportedLanguages = []string{
	"العربية", "Аԥсуа бызшәа", "Bahasa Acèh", "Lwo", "Qafaraf", "Shqip", "DhoAlur", "አማርኛ",
	"English", "Հայերեն", "অসমীয়া", "Авар мацӏ", "अवधी", "Aymar aru", "Azərbaycan dili",
	"Polski", "فارسی", "Basa Bali", "بلوچی", "Bamanankan", "Bantu", "Wawle", "Башҡорт теле",
	"Euskara", "Cakap Karo", "Sahap Simalungun", "Hata Batak Toba", "Davvisámegiella", "Беларуская",
	"Ichibemba", "বাংলা", "Betawi", "भोजपुरी", "Bikol", "Bosanski",
	"Português (Portugal)", "Português (Brasil)", "Brezhoneg", "Български", "Буряад хэлэн",
	"Català", "Binisaya", "Finu' Chamoru", "Нохчийн мотт", "Chichewa", "Fosun Chuuk", "Чӑвашла",
	"Corsu", "Kreyòl ayisyen", "Kreol seselwa", "Hrvatski",
	"دری", "ދިވެހި", "Thuɔŋjäŋ", "עברית", "डोगरी", "Dombe", "Julakan", "རྫོང་ཁ",
	"Dansk", "Deutsch",
	"Eesti", "Eʋegbe",
	"Føroyskt", "Na Vosa Vakaviti", "Filipino", "Fɔngbè", "Frysk", "Furlan", "Fulfulde",
	"Gã", "Gàidhlig", "Galego", "Avañe'ẽ", "ગુજરાતી",
	"Nederlands", "Afrikaans", "Hakha Chin", "한국어", "Hausa", "ʻŌlelo Hawaiʻi",
	"Hiligaynon", "हिन्दी", "Hmoob", "Magyar", "Hunsrik", "Ελληνικά",
	"Jaku Iban", "Íslenska", "Asụsụ Igbo", "Ilokano", "Bahasa Indonesia", "Gaeilge",
	"Basa Jawa", "Jingpho",
	"Kalaallisut", "ಕನ್ನಡ", "Kanuri", "Kapampangan", "Қазақ тілі", "Ka Ktien Khasi", "ភាសាខ្មែរ",
	"Rukiga", "Kikongo", "Ikinyarwanda", "Kituba", "Kokborok", "Коми кыв", "कोंकणी",
	"Krio", "Kurdî (Kurmancî)", "کوردی (سۆرانی)", "Кыргызча",
	"ພາສາລາວ", "Latgaļu", "Latina", "Latviešu", "Ligure", "Limburgs", "Lingála", "Lietuvių",
	"Lumbaart", "Luganda", "Dholuo", "Lëtzebuergesch",
	"Bahasa Melayu", "Македонски", "Bhâsa Madhurâ", "मैथिली", "Basa Mangkasara'", "Malagasy",
	"بهاس ملايو (جاوي)", "മലയാളം", "Malti", "Qyol Mam", "Gaelg", "Te Reo Māori", "मराठी",
	"Олык марий", "Kajin M̧ajeļ", "मारवाड़ी", "Kreol morisien", "Maaya t'aan",
	"ꯃꯩꯇꯩꯂꯣꯟ", "Baso Minangkabau", "Mizo ṭawng", "Монгол хэл", "မြန်မာဘာသာ",
	"ߒߞߏ", "Norsk", "Nahuatl", "isiNdebele", "ChiNdau", "नेपाली",
	"नेपाल भाषा", "Русский", "日本語", "Thok Nath",
	"Occitan", "ଓଡ଼ିଆ", "Afaan Oromoo", "Ирон æвзаг",
	"Salitan Pangasinan", "Papiamentu", "پښتو", "Patwa", "संस्कृतम्", "Français",
	"Français (Canada)", "Suomi", "ਪੰਜਾਬੀ (ਗੁਰਮੁਖੀ)", "پنجابی (شاہ مکھی)",
	"Q'eqchi'", "粵語", "Runasimi", "Esperanto",
	"Romani", "Română", "Ikirundi",
	"Gagana Sāmoa", "Sängö", "Čeština", "Sepedi", "Српски", "Sesotho", "လိၵ်ႈတႆး", "ChiShona",
	"Sicilianu", "Ślůnski", "سنڌي", "සිංහල", "Slovenčina", "Slovenščina", "Soomaali",
	"Basa Sunda", "Sosoxui", "Kiswahili", "siSwati",
	"Reo Tahiti", "Тоҷикӣ", "Tamaziɣt", "ⵜⴰⵎⴰⵣⵉⵖⵜ", "தமிழ்", "Татарча",
	"Къырымтатарджа (Кирилл)", "Español", "བོད་སྐད་", "తెలుగు", "Tetun", "ภาษาไทย",
	"Türkçe", "Svenska", "ქართული", "ᐃᓄᒃᑎᑐᑦ",
	"Inuktitut", "Santali", "ᱥᱟᱱᱛᱟᱲᱤ",
	"Qırımtatarca (Latin)", "ትግርኛ", "Tiv", "Tok Pisin", "Lea fakatonga",
	"简体中文", "繁體中文", "Tshiluba", "Xitsonga", "Setswana",
	"ತುಳು", "Chitumbuka", "Türkmençe", "Тыва дыл", "Twi",
	"Удмурт кыл", "Українська", "اردو", "ئۇيغۇرچە", "Oʻzbekcha",
	"Tshivenḓa", "Vèneto", "Tiếng Việt",
	"Winaray", "Wolof",
	"Cymraeg",
	"Italiano", "Саха тыла", "ייִדיש", "Yorùbá",
	"Diidxazá", "isiZulu",
}

// CountLanguages trả về tổng số ngôn ngữ đã khai báo
func CountLanguages() int {
	return len(SupportedLanguages)
}

// IsLanguageSupported kiểm tra tên ngôn ngữ bản ngữ có trong danh sách không
func IsLanguageSupported(name string) bool {
	for _, lang := range SupportedLanguages {
		if lang == name {
			return true
		}
	}
	return false
}
