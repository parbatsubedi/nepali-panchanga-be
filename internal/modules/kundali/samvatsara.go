package kundali

import (
	"strings"
	"time"

	"nepali-panchanga-be/internal/modules/astronomy"
	"nepali-panchanga-be/internal/modules/astronomy/suryasiddhanta"
	"nepali-panchanga-be/internal/modules/element"
	"nepali-panchanga-be/internal/modules/panchanga"
)

// samvatsaraNames spells samvatsaras in English, in the same order.
var samvatsaraNames = strings.Fields(
	"Prabhava Vibhava Shukla Pramoda Prajapati Angira Shrimukha Bhava Yuva Dhata " +
		"Ishvara Bahudhanya Pramathi Vikrama Vrisha Chitrabhanu Subhanu Tarana Parthiva Vyaya " +
		"Sarvajit Sarvadhari Virodhi Vikriti Khara Nandana Vijaya Jaya Manmatha Durmukha " +
		"Hemalambi Vilambi Vikari Sharvari Plava Shubhakrit Shobhakrit Krodhi Vishvavasu Parabhava " +
		"Plavanga Kilaka Saumya Sadharana Virodhakrit Paridhavi Pramadi Ananda Rakshasa Nala " +
		"Pingala Kalayukta Siddharthi Raudra Durmati Dundubhi Rudhirodgari Raktakshi Krodhana Kshaya")

var samvatsaras = strings.Fields("प्रभव विभव शुक्ल प्रमोद प्रजापति अङ्गिरा श्रीमुख भाव युवा धाता ईश्वर बहुधान्य प्रमाथी " +
	"विक्रम वृष चित्रभानु सुभानु तारण पार्थिव व्यय सर्वजित् सर्वधारी विरोधी विकृति खर नन्दन विजय जय मन्मथ दुर्मुख " +
	"हेमलम्बी विलम्बी विकारी शार्वरी प्लव शुभकृत् शोभन क्रोधी विश्वावसु पराभव प्लवङ्ग कीलक सौम्य साधारण विरोधकृत् " +
	"परिधावी प्रमादी आनन्द राक्षस नल पिङ्गल कालयुक्त सिद्धार्थी रौद्र दुर्मति दुन्दुभि रुधिरोद्गारी रक्ताक्षी क्रोधन क्षय")

// samvatsara names the lunar year of an instant: the Jovian year running at the
// Mesha sankranti (about 14 April) within that year.
func samvatsara(s *panchanga.Service, at time.Time, zone *time.Location) (element.Name, error) {
	m, err := s.LunarMonth(at, zone)
	if err != nil {
		return element.Name{}, err
	}
	// Walk back to Chaitra, and past an extra Chaitra to the first of the two.
	for {
		prev, err := s.LunarMonth(m.Start.Add(-48*time.Hour), zone)
		if err != nil {
			return element.Name{}, err
		}
		if m.ID == 1 && prev.ID != 1 {
			break
		}
		m = prev
	}
	i := suryasiddhanta.Samvatsara(astronomy.JulianDay(time.Date(m.Start.Year(), time.April, 14, 0, 0, 0, 0, zone)))
	return element.Name{ID: i + 1, EN: samvatsaraNames[i], NE: samvatsaras[i]}, nil
}
