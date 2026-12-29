// Package locale answers in the language the client asks for with Accept-Language.
//
// Data carries both spellings (name and name_ne). For Nepali, the plain field and
// the envelope message take the Nepali value; the _ne fields stay. Without the
// header, or for English, responses are unchanged.
package locale

import (
	"bytes"
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	English = "en"
	Nepali  = "ne"
)

type contextKey struct{}

// Parse returns the supported language the header prefers, English by default.
func Parse(header string) string {
	best, bestWeight := English, 0.0
	for _, part := range strings.Split(header, ",") {
		tag, parameters, _ := strings.Cut(strings.TrimSpace(part), ";")
		language, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
		if language != English && language != Nepali {
			continue
		}
		weight := 1.0
		if value, found := strings.CutPrefix(strings.TrimSpace(parameters), "q="); found {
			parsed, err := strconv.ParseFloat(value, 64)
			if err != nil {
				continue
			}
			weight = parsed
		}
		if weight > bestWeight {
			best, bestWeight = language, weight
		}
	}
	return best
}

// With stores the language of a request.
func With(ctx context.Context, language string) context.Context {
	return context.WithValue(ctx, contextKey{}, language)
}

// From is the language of the request behind ctx, English when there is none.
func From(ctx context.Context) string {
	if language, ok := ctx.Value(contextKey{}).(string); ok {
		return language
	}
	return English
}

// Text picks the wording for the language of ctx.
func Text(ctx context.Context, english, nepali string) string {
	if From(ctx) == Nepali {
		return nepali
	}
	return english
}

type buffer struct {
	gin.ResponseWriter
	body bytes.Buffer
}

func (writer *buffer) Write(data []byte) (int, error)       { return writer.body.Write(data) }
func (writer *buffer) WriteString(data string) (int, error) { return writer.body.WriteString(data) }

// Middleware records the language and rewrites JSON responses for Nepali.
func Middleware() gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		language := Parse(ginContext.GetHeader("Accept-Language"))
		ginContext.Request = ginContext.Request.WithContext(With(ginContext.Request.Context(), language))
		ginContext.Header("Vary", "Accept-Language")
		ginContext.Header("Content-Language", language)
		// A WebSocket takes over the connection, so there is nothing to rewrite.
		if language != Nepali || ginContext.GetHeader("Upgrade") != "" {
			ginContext.Next()
			return
		}
		original := ginContext.Writer
		writer := &buffer{ResponseWriter: original}
		ginContext.Writer = writer
		// Restored on a panic too, so that recovery writes straight to the client.
		defer func() { ginContext.Writer = original }()
		ginContext.Next()
		if writer.body.Len() == 0 {
			return
		}
		body := writer.body.Bytes()
		if strings.HasPrefix(original.Header().Get("Content-Type"), "application/json") {
			body = Localize(body)
		}
		_, _ = original.Write(body)
	}
}

// Localize puts Nepali into an API envelope. Input it cannot read is returned as is.
func Localize(body []byte) []byte {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var envelope map[string]any
	if err := decoder.Decode(&envelope); err != nil {
		return body
	}
	code := ""
	if failure, ok := envelope["error"].(map[string]any); ok {
		code, _ = failure["code"].(string)
	}
	if message, ok := envelope["message"].(string); ok {
		envelope["message"] = Message(message, code)
	}
	walk(envelope["data"])
	walk(envelope["meta"])
	localized, err := json.Marshal(envelope)
	if err != nil {
		return body
	}
	return localized
}

// walk replaces every x with x_ne, and translates the reasons of upload problems.
func walk(value any) {
	switch node := value.(type) {
	case []any:
		for _, child := range node {
			walk(child)
		}
	case map[string]any:
		for key, child := range node {
			if nepali, ok := child.(string); ok && nepali != "" {
				if plain, found := strings.CutSuffix(key, "_ne"); found {
					if _, exists := node[plain]; exists {
						node[plain] = nepali
					}
				}
			}
			if reason, ok := child.(string); ok && key == "reason" {
				node[key] = Message(reason, "")
			}
			walk(child)
		}
	}
}
