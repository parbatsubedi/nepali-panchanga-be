package locale

import (
	"regexp"
	"strings"
)

// Message is the Nepali for an English API message. A message that is not listed
// here falls back to the wording of its error code, then to the English.
func Message(english, code string) string {
	if nepali, ok := messages[english]; ok {
		return nepali
	}
	for _, pattern := range patterns {
		if pattern.english.MatchString(english) {
			return pattern.english.ReplaceAllString(english, pattern.nepali)
		}
	}
	// A wrapped error reads "general: detail".
	if general, detail, found := strings.Cut(english, ": "); found {
		if nepali, ok := messages[general]; ok {
			return nepali + ": " + Message(detail, "")
		}
	}
	if nepali, ok := codes[code]; ok {
		return nepali
	}
	return english
}

var codes = map[string]string{
	"INVALID":         "पठाइएको विवरण मिलेन",
	"INVALID_REQUEST": "अनुरोध मिलेन",
	"UNAUTHORIZED":    "फेरि साइन इन गर्नुहोस्",
	"FORBIDDEN":       "यो काम गर्ने अनुमति छैन",
	"NOT_FOUND":       "भेटिएन",
	"INTERNAL":        "भित्री त्रुटि भयो",
	"INTERNAL_ERROR":  "भित्री त्रुटि भयो",
}

var patterns = []struct {
	english *regexp.Regexp
	nepali  string
}{
	{regexp.MustCompile(`^(\w+) is required and must be a number$`), "$1 अनिवार्य छ र सङ्ख्या हुनुपर्छ"},
	{regexp.MustCompile(`^You can only add your contacts: (.+)$`), "आफ्ना सम्पर्क मात्र थप्न सकिन्छ: $1"},
	{regexp.MustCompile(`^"(.*)" is not the expected form$`), `"$1" अपेक्षित ढाँचामा छैन`},
	{regexp.MustCompile(`^has (\d+) values but (\w+) has (\d+)$`), "यसमा $1 मान छन् तर $2 मा $3"},
	{regexp.MustCompile(`^(\S+) does not go with (\S+)$`), "$1 र $2 मेल खाँदैनन्"},
	{regexp.MustCompile(`^(\S+) after sunrise does not give (\S+)$`), "सूर्योदयपछिको $1 ले $2 दिँदैन"},
	{regexp.MustCompile(`^the page says (\d+) but the date is (\S+)$`), "पृष्ठमा $1 छ तर मिति $2 हो"},
	{regexp.MustCompile(`^(\S+) is printed but we calculate (\S+)$`), "$1 छापिएको छ तर हाम्रो गणना $2 हो"},
	{regexp.MustCompile(`^the page has (\d+) rows and (\d+) were sent$`), "पृष्ठमा $1 हरफ छन् तर $2 पठाइए"},
	{regexp.MustCompile(`^the dates are not consecutive at (\S+)$`), "$1 मा मिति क्रम टुट्यो"},
	{regexp.MustCompile(`^(\w+) of (\S+) is still empty$`), "$2 को $1 अझै खाली छ"},
}

var messages = map[string]string{
	"period must be day, month or year":                            "अवधि day, month वा year हुनुपर्छ",
	"send groom and bride, each with time, tz and one of ad or bs": "वर र वधू दुवैको समय, समय क्षेत्र र ई.सं. वा वि.सं. मिति पठाउनुहोस्",
	"locations":                 "स्थानहरू",
	"something went wrong":      "केही बिग्रियो",
	"place not found":           "स्थान भेटिएन",
	"parent must be a place id": "parent मा स्थानको id हुनुपर्छ",
	"OK":                        "ठीक छ",
	"Healthy":                   "सेवा चालु छ",
	"Calculation successful":    "गणना सफल भयो",
	"Conversion successful":     "मिति परिवर्तन सफल भयो",
	"Calendar year":             "वर्षको पात्रो",
	"Uploaded":                  "अपलोड भयो",
	"Page read":                 "पृष्ठ पढियो",
	"Approved":                  "स्वीकृत भयो",
	"Official values":           "आधिकारिक मान",

	"Not found":          "भेटिएन",
	"Route not found":    "यो ठेगाना छैन",
	"Method not allowed": "यो विधि प्रयोग गर्न पाइँदैन",
	"Internal error":     "भित्री त्रुटि भयो",
	"uploading needs accounts, which are off":       "अपलोड गर्न खाता प्रणाली चाहिन्छ, जुन बन्द छ",
	"Only an administrator can do this":             "यो काम प्रशासकले मात्र गर्न सक्नुहुन्छ",
	"Another administrator has to change your role": "तपाईंको भूमिका अर्को प्रशासकले मात्र फेर्न सक्नुहुन्छ",
	"Role must be user or admin":                    "भूमिका user वा admin हुनुपर्छ",
	"Sign in again":                                 "फेरि साइन इन गर्नुहोस्",
	"Too many requests, try later":                  "धेरै अनुरोध भए, केही बेरपछि प्रयास गर्नुहोस्",
	"Invalid JSON body":                             "पठाइएको JSON मिलेन",
	"Unreadable body":                               "पठाइएको विवरण पढ्न सकिएन",
	"Calculation failed":                            "गणना गर्न सकिएन",
	"at must be RFC 3339, for example 2026-04-14T06:00:00+05:45 (encode + as %2B)": "at RFC 3339 ढाँचामा हुनुपर्छ, जस्तै 2026-04-14T06:00:00+05:45 (+ लाई %2B लेख्नुहोस्)",

	"could not be read": "पढ्न सकिएन",
	"date does not exist or is out of range; use YYYY-MM-DD":  "यो मिति छैन वा दायराबाहिर छ; YYYY-MM-DD लेख्नुहोस्",
	"date does not exist; use YYYY-MM-DD":                     "यो मिति छैन; YYYY-MM-DD लेख्नुहोस्",
	"date must be an AD date, YYYY-MM-DD":                     "मिति इस्वी (AD) मा YYYY-MM-DD हुनुपर्छ",
	"time must be HH:MM":                                      "समय HH:MM ढाँचामा हुनुपर्छ",
	"at must be RFC 3339 (encode + as %2B)":                   "at RFC 3339 ढाँचामा हुनुपर्छ (+ लाई %2B लेख्नुहोस्)",
	"send time, lat, lon, tz and one of ad or bs":             "time, lat, lon, tz र ad वा bs मध्ये एक पठाउनुहोस्",
	"the topics are dreams and moles":                         "विषय सपना वा कोठी मात्र हो",
	"Request successful":                                      "अनुरोध सफल भयो",
	"unknown timezone":                                        "समय क्षेत्र चिनिएन",
	"give lat, lon and tz (IANA zone name) together, or none": "lat, lon र tz (IANA नाम) सँगै दिनुहोस्, वा कुनै नदिनुहोस्",
	"latitude must be within ±65 and longitude within ±180":   "अक्षांश ±65 र देशान्तर ±180 भित्र हुनुपर्छ",
	"method must be surya or drik":                            "method surya वा drik हुनुपर्छ",
	"instant is outside the supported years 1900-2100":        "समय १९००–२१०० को दायराबाहिर छ",

	"start must be a BS date, YYYY-MM-DD": "सुरु मिति वि.सं. मा YYYY-MM-DD हुनुपर्छ",
	"the file could not be processed":     "फाइल प्रशोधन गर्न सकिएन",
	"the PDF may be at most 40 MB":        "PDF बढीमा ४० MB को हुन सक्छ",
	"send the rows of the page":           "पृष्ठका हरफ पठाउनुहोस्",
	"no official values for this date":    "यो मितिको आधिकारिक मान छैन",
	"the file is not a readable PDF":      "यो पढ्न मिल्ने PDF होइन",
	"no such upload or page":              "त्यस्तो अपलोड वा पृष्ठ छैन",
	"no day table was found on this page": "यो पृष्ठमा दिनको तालिका भेटिएन",
	"the rows cannot be approved":         "हरफ स्वीकृत गर्न सकिँदैन",

	"enter a valid email address":                                        "सही इमेल ठेगाना लेख्नुहोस्",
	"temporary email addresses are not accepted":                         "अस्थायी इमेल ठेगाना स्वीकार गरिँदैन",
	"this email domain cannot receive mail":                              "यो इमेल डोमेनमा पत्र पुग्दैन",
	"Enter the mobile number with its country code, like +9779812345678": "मोबाइल नम्बर देश कोडसहित लेख्नुहोस्, जस्तै +9779812345678",
	"Wrong or expired code":                                              "कोड गलत वा म्याद सकिएको छ",
	"Wrong sign-in details":                                              "साइन इन विवरण मिलेन",
	"Google sign-in is not configured":                                   "Google साइन इन मिलाइएको छैन",
	"Register this Google account first":                                 "पहिले यो Google खाताबाट दर्ता गर्नुहोस्",
	"Username must be 3 to 30 letters, digits, dots or underscores":      "प्रयोगकर्ता नाम ३ देखि ३० अक्षर, अङ्क, थोप्ला वा _ को हुनुपर्छ",
	"Password must be 10 to 200 characters":                              "पासवर्ड १० देखि २०० अक्षरको हुनुपर्छ",
	"Invalid device keys":                                                "उपकरणका कुञ्जी मिलेनन्",
	"The device is not signed by the identity key":                       "उपकरणमा पहिचान कुञ्जीको हस्ताक्षर छैन",
	"That username, number or email is already registered":               "यो प्रयोगकर्ता नाम, नम्बर वा इमेल पहिले नै दर्ता छ",
	"Approve this device from one already signed in":                     "साइन इन भइसकेको अर्को उपकरणबाट यसलाई स्वीकृत गर्नुहोस्",
	"This device is not approved yet":                                    "यो उपकरण अझै स्वीकृत भएको छैन",
	"Remove a device first":                                              "पहिले एउटा उपकरण हटाउनुहोस्",

	"Invalid X25519 prekey":          "X25519 प्रीकी मिलेन",
	"Invalid ML-KEM-768 prekey":      "ML-KEM-768 प्रीकी मिलेन",
	"Invalid prekey id or signature": "प्रीकी क्रमाङ्क वा हस्ताक्षर मिलेन",
	"Too many prekeys":               "प्रीकी धेरै भए",
	"Prekey ids must increase":       "प्रीकी क्रमाङ्क बढ्दो हुनुपर्छ",

	"Choose another user":     "अर्को प्रयोगकर्ता छान्नुहोस्",
	"Too many users":          "प्रयोगकर्ता धेरै भए",
	"Invalid message":         "सन्देश मिलेन",
	"Invalid acknowledgement": "प्राप्ति सूचना मिलेन",
	"Unknown type":            "प्रकार चिनिएन",
	"Send client_id, kind and either ciphertext or recipients": "client_id, kind र ciphertext वा recipients पठाउनुहोस्",
	"Each recipient needs a ciphertext of at most 64 KB":       "हरेक प्राप्तकर्तालाई बढीमा ६४ KB को ciphertext चाहिन्छ",
	"This user cannot be messaged":                             "यो प्रयोगकर्तालाई सन्देश पठाउन सकिँदैन",
	"A direct message needs one ciphertext per device":         "सीधा सन्देशमा हरेक उपकरणका लागि एउटा ciphertext चाहिन्छ",
	"Acknowledge 1 to 100 messages":                            "१ देखि १०० सन्देशको प्राप्ति पठाउनुहोस्",

	"A group needs a name of at most 200 bytes":            "समूहलाई बढीमा २०० बाइटको नाम चाहिन्छ",
	"Only a group admin can do this":                       "समूह व्यवस्थापकले मात्र यो गर्न सक्छन्",
	"A group holds 256 members":                            "समूहमा बढीमा २५६ सदस्य रहन्छन्",
	"Only an admin can remove others, and not the creator": "व्यवस्थापकले मात्र अरूलाई हटाउन सक्छन्, समूह बनाउनेलाई होइन",
	"role must be cohost or member":                        "भूमिका cohost वा member हुनुपर्छ",
	"The creator's role cannot change":                     "समूह बनाउनेको भूमिका बदलिँदैन",

	"A puja needs a title and starts_at":                       "पूजालाई शीर्षक र सुरु हुने समय चाहिन्छ",
	"max_members must be 2 to 1000":                            "max_members २ देखि १००० हुनुपर्छ",
	"status must be scheduled, live or ended":                  "status scheduled, live वा ended हुनुपर्छ",
	"Only a host can do this":                                  "आयोजकले मात्र यो गर्न सक्छन्",
	"This puja has ended":                                      "यो पूजा सकिसक्यो",
	"This puja is full":                                        "यो पूजा भरिसक्यो",
	"Add 1 to 100 users":                                       "१ देखि १०० जना थप्नुहोस्",
	"The host cannot leave; end the puja instead":              "आयोजक छोड्न सक्दैनन्; बरु पूजा समाप्त गर्नुहोस्",
	"Only a host can remove others":                            "आयोजकले मात्र अरूलाई हटाउन सक्छन्",
	"Only the host changes other roles":                        "मुख्य आयोजकले मात्र अरूको भूमिका बदल्छन्",
	"max_uses must be 1 to 1000 and expires_in_hours 1 to 720": "max_uses १–१००० र expires_in_hours १–७२० हुनुपर्छ",
	"The host removed you from this puja":                      "आयोजकले तपाईंलाई यो पूजाबाट हटाउनुभएको छ",

	"Calls are not configured":                              "कल सेवा मिलाइएको छैन",
	"This user cannot be called":                            "यो प्रयोगकर्तालाई कल गर्न सकिँदैन",
	"Only a host can start the call":                        "आयोजकले मात्र कल सुरु गर्न सक्छन्",
	"Only a host can end the call":                          "आयोजकले मात्र कल समाप्त गर्न सक्छन्",
	"Type at least 3 letters":                               "कम्तीमा ३ अक्षर लेख्नुहोस्",
	"Give a first and a last name of up to 40 letters each": "४० अक्षरसम्मको नाम र थर दिनुहोस्",
	"Could not make a username; try again":                  "प्रयोगकर्ता नाम बनाउन सकिएन; फेरि प्रयास गर्नुहोस्",
	"Send the notification token":                           "सूचना टोकन पठाउनुहोस्",
	"Too many connections, try again shortly":               "धेरै जडान भए, केही बेरमा फेरि प्रयास गर्नुहोस्",
	"Invalid typing":                                        "टाइपिङ सन्देश मिलेन",
}
