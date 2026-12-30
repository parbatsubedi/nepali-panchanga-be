-- Country calling codes, offered when a number is typed, and kept beside each number.
CREATE TABLE country_codes (
  dial_code text PRIMARY KEY,
  iso text NOT NULL,
  name_en text NOT NULL,
  name_ne text NOT NULL,
  position int NOT NULL
);
INSERT INTO country_codes (dial_code, iso, name_en, name_ne, position) VALUES
  ('+977', 'NP', 'Nepal', 'नेपाल', 0),
  ('+91', 'IN', 'India', 'भारत', 1),
  ('+975', 'BT', 'Bhutan', 'भुटान', 2),
  ('+880', 'BD', 'Bangladesh', 'बङ्गलादेश', 3),
  ('+86', 'CN', 'China', 'चीन', 4),
  ('+94', 'LK', 'Sri Lanka', 'श्रीलङ्का', 5),
  ('+92', 'PK', 'Pakistan', 'पाकिस्तान', 6),
  ('+960', 'MV', 'Maldives', 'माल्दिभ्स', 7),
  ('+971', 'AE', 'United Arab Emirates', 'संयुक्त अरब इमिरेट्स', 8),
  ('+974', 'QA', 'Qatar', 'कतार', 9),
  ('+966', 'SA', 'Saudi Arabia', 'साउदी अरेबिया', 10),
  ('+965', 'KW', 'Kuwait', 'कुवेत', 11),
  ('+968', 'OM', 'Oman', 'ओमान', 12),
  ('+973', 'BH', 'Bahrain', 'बहराइन', 13),
  ('+972', 'IL', 'Israel', 'इजरायल', 14),
  ('+60', 'MY', 'Malaysia', 'मलेसिया', 15),
  ('+65', 'SG', 'Singapore', 'सिङ्गापुर', 16),
  ('+66', 'TH', 'Thailand', 'थाइल्यान्ड', 17),
  ('+81', 'JP', 'Japan', 'जापान', 18),
  ('+82', 'KR', 'South Korea', 'दक्षिण कोरिया', 19),
  ('+852', 'HK', 'Hong Kong', 'हङकङ', 20),
  ('+853', 'MO', 'Macau', 'मकाउ', 21),
  ('+886', 'TW', 'Taiwan', 'ताइवान', 22),
  ('+84', 'VN', 'Vietnam', 'भियतनाम', 23),
  ('+63', 'PH', 'Philippines', 'फिलिपिन्स', 24),
  ('+62', 'ID', 'Indonesia', 'इन्डोनेसिया', 25),
  ('+61', 'AU', 'Australia', 'अस्ट्रेलिया', 26),
  ('+64', 'NZ', 'New Zealand', 'न्युजिल्यान्ड', 27),
  ('+1', 'US', 'United States and Canada', 'अमेरिका र क्यानडा', 28),
  ('+44', 'GB', 'United Kingdom', 'बेलायत', 29),
  ('+353', 'IE', 'Ireland', 'आयरल्यान्ड', 30),
  ('+49', 'DE', 'Germany', 'जर्मनी', 31),
  ('+33', 'FR', 'France', 'फ्रान्स', 32),
  ('+39', 'IT', 'Italy', 'इटाली', 33),
  ('+34', 'ES', 'Spain', 'स्पेन', 34),
  ('+351', 'PT', 'Portugal', 'पोर्चुगल', 35),
  ('+31', 'NL', 'Netherlands', 'नेदरल्यान्ड्स', 36),
  ('+32', 'BE', 'Belgium', 'बेल्जियम', 37),
  ('+41', 'CH', 'Switzerland', 'स्विट्जरल्यान्ड', 38),
  ('+43', 'AT', 'Austria', 'अस्ट्रिया', 39),
  ('+45', 'DK', 'Denmark', 'डेनमार्क', 40),
  ('+46', 'SE', 'Sweden', 'स्वीडेन', 41),
  ('+47', 'NO', 'Norway', 'नर्वे', 42),
  ('+358', 'FI', 'Finland', 'फिनल्यान्ड', 43),
  ('+48', 'PL', 'Poland', 'पोल्यान्ड', 44),
  ('+40', 'RO', 'Romania', 'रोमानिया', 45),
  ('+385', 'HR', 'Croatia', 'क्रोएसिया', 46),
  ('+356', 'MT', 'Malta', 'माल्टा', 47),
  ('+357', 'CY', 'Cyprus', 'साइप्रस', 48),
  ('+7', 'RU', 'Russia', 'रुस', 49),
  ('+90', 'TR', 'Turkey', 'टर्की', 50),
  ('+27', 'ZA', 'South Africa', 'दक्षिण अफ्रिका', 51),
  ('+52', 'MX', 'Mexico', 'मेक्सिको', 52),
  ('+55', 'BR', 'Brazil', 'ब्राजिल', 53);
ALTER TABLE users ADD COLUMN country_code text REFERENCES country_codes (dial_code);
UPDATE users SET country_code = (
  SELECT dial_code FROM country_codes WHERE starts_with(users.phone, dial_code) ORDER BY length(dial_code) DESC LIMIT 1
) WHERE phone IS NOT NULL;

-- What each account did and from where, for the account itself and for administrators.
CREATE TABLE user_activity (
  id bigserial PRIMARY KEY,
  user_id text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  action text NOT NULL,
  device_id text NOT NULL DEFAULT '',
  detail text NOT NULL DEFAULT '',
  ip text NOT NULL DEFAULT '',
  user_agent text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX user_activity_user ON user_activity (user_id, id DESC);
CREATE INDEX user_activity_created ON user_activity (created_at);
