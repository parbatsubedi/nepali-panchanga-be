package notify

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"strings"
	"time"
)

// Message is one email: the text is for readers that do not show HTML.
type Message struct {
	Subject, Text, HTML string
}

//go:embed code.html
var templates embed.FS

var codeTemplate = htmltemplate.Must(htmltemplate.ParseFS(templates, "code.html"))

type codeWords struct {
	Lang, Subject, Brand, Heading, Intro, Expires, Ignore string
}

var codeLanguages = map[string]codeWords{
	"en": {Lang: "en", Subject: "Your verification code", Brand: "Nepali Panchanga", Heading: "Verify your email",
		Intro: "Enter this code to continue creating your account.", Expires: "The code works for %d minutes.",
		Ignore: "If you did not ask for it, you can ignore this email. Nobody can use your address without the code."},
	"ne": {Lang: "ne", Subject: "तपाईंको प्रमाणीकरण कोड", Brand: "नेपाली पञ्चाङ्ग", Heading: "आफ्नो इमेल प्रमाणित गर्नुहोस्",
		Intro: "खाता बनाउन जारी राख्न यो कोड लेख्नुहोस्।", Expires: "यो कोड %d मिनेटसम्म चल्छ।",
		Ignore: "तपाईंले यो माग्नुभएको होइन भने यो इमेल बेवास्ता गर्नुहोस्। कोड बिना कसैले तपाईंको ठेगाना प्रयोग गर्न सक्दैन।"},
}

// CodeEmail is the message that carries a verification code, in "en" or "ne".
func CodeEmail(lang, code string, lives time.Duration) (Message, error) {
	words, ok := codeLanguages[lang]
	if !ok {
		words = codeLanguages["en"]
	}
	words.Expires = fmt.Sprintf(words.Expires, int(lives.Minutes()))
	var html bytes.Buffer
	if err := codeTemplate.Execute(&html, struct {
		codeWords
		Code string
		Wide bool
	}{words, code, false}); err != nil {
		return Message{}, err
	}
	text := strings.Join([]string{words.Heading, words.Intro, code, words.Expires, words.Ignore, words.Brand}, "\n\n")
	return Message{Subject: words.Subject, Text: text, HTML: html.String()}, nil
}

var welcomeLanguages = map[string]codeWords{
	"en": {Lang: "en", Subject: "Registration successful", Brand: "Nepali Panchanga", Heading: "Registration successful",
		Intro: "Your account is ready. This is your username.", Expires: "Sign in with it, or with your mobile number.",
		Ignore: "If you did not create this account, you can ignore this email."},
	"ne": {Lang: "ne", Subject: "दर्ता सफल भयो", Brand: "नेपाली पञ्चाङ्ग", Heading: "दर्ता सफल भयो",
		Intro: "तपाईंको खाता तयार छ। तपाईंको प्रयोगकर्ता नाम यो हो।", Expires: "यो नाम वा मोबाइल नम्बरले साइन इन गर्नुहोस्।",
		Ignore: "तपाईंले यो खाता बनाउनुभएको होइन भने यो इमेल बेवास्ता गर्नुहोस्।"},
}

// WelcomeEmail tells a new account its username, in "en" or "ne".
func WelcomeEmail(lang, username string) (Message, error) {
	words, ok := welcomeLanguages[lang]
	if !ok {
		words = welcomeLanguages["en"]
	}
	var html bytes.Buffer
	if err := codeTemplate.Execute(&html, struct {
		codeWords
		Code string
		Wide bool
	}{words, username, true}); err != nil {
		return Message{}, err
	}
	text := strings.Join([]string{words.Heading, words.Intro, username, words.Expires, words.Ignore, words.Brand}, "\n\n")
	return Message{Subject: words.Subject, Text: text, HTML: html.String()}, nil
}

// Compose writes the message as it goes on the wire. The recipient must already
// be validated, so that it cannot add headers.
func Compose(from *mail.Address, to string, message Message) ([]byte, error) {
	var body bytes.Buffer
	parts := multipart.NewWriter(&body)
	// The last part a reader understands is the one shown, so HTML goes last.
	for _, part := range []struct{ kind, content string }{{"text/plain", message.Text}, {"text/html", message.HTML}} {
		if part.content == "" {
			continue
		}
		writer, err := parts.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {part.kind + "; charset=utf-8"},
			"Content-Transfer-Encoding": {"quoted-printable"},
		})
		if err != nil {
			return nil, err
		}
		encoder := quotedprintable.NewWriter(writer)
		if _, err := encoder.Write([]byte(part.content)); err != nil {
			return nil, err
		}
		if err := encoder.Close(); err != nil {
			return nil, err
		}
	}
	if err := parts.Close(); err != nil {
		return nil, err
	}
	header := "From: " + from.String() + "\r\nTo: " + to + "\r\nSubject: " + mime.QEncoding.Encode("utf-8", message.Subject) +
		"\r\nDate: " + time.Now().Format(time.RFC1123Z) +
		"\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=" + parts.Boundary() + "\r\n\r\n"
	return append([]byte(header), body.Bytes()...), nil
}
