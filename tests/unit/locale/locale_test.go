package locale_test

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"nepali-panchanga-be/internal/platform/locale"
	"nepali-panchanga-be/internal/platform/response"
)

func TestParse(t *testing.T) {
	for header, want := range map[string]string{
		"": "en", "ne": "ne", "ne-NP,ne;q=0.9,en;q=0.8": "ne", "en-US,en;q=0.9": "en",
		"fr, ne;q=0.4": "ne", "en;q=0.2, ne;q=0.9": "ne", "ne;q=0": "en", "hi": "en",
	} {
		if got := locale.Parse(header); got != want {
			t.Errorf("Parse(%q) = %q, want %q", header, got, want)
		}
	}
}

func get(t *testing.T, language string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(locale.Middleware())
	router.GET("/", func(ginContext *gin.Context) {
		response.OK(ginContext, http.StatusOK, "Calculation successful", map[string]any{
			"month_name": "Kartik", "month_name_ne": "कात्तिक", "id": 9007199254740993,
			"days": []any{map[string]any{"name": "Ravivara", "name_ne": "आइतबार"}},
		}, nil)
	})
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Language", language)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return recorder, body
}

func TestMiddleware(t *testing.T) {
	recorder, body := get(t, "ne")
	text := recorder.Body.String()
	for _, want := range []string{`"month_name":"कात्तिक"`, `"name":"आइतबार"`, `"month_name_ne":"कात्तिक"`, "9007199254740993"} {
		if !strings.Contains(text, want) {
			t.Errorf("Nepali response lacks %s: %s", want, text)
		}
	}
	if body["message"] != "गणना सफल भयो" || recorder.Header().Get("Content-Language") != "ne" {
		t.Errorf("message %v, header %v", body["message"], recorder.Header())
	}
	recorder, body = get(t, "en")
	if !strings.Contains(recorder.Body.String(), `"name":"Ravivara"`) || body["message"] != "Calculation successful" {
		t.Errorf("English response changed: %s", recorder.Body.String())
	}
	if locale.Text(context.Background(), "a", "b") != "a" {
		t.Error("a request without a language is English")
	}
}

// Every literal message the API can send has a Nepali wording.
func TestEveryMessageIsTranslated(t *testing.T) {
	// The position of the message among the arguments of each call.
	calls := map[string]int{"Invalid": 0, "Forbidden": 0, "Conflict": 1, "New": 2, "Fail": 3, "OK": 2}
	files := token.NewFileSet()
	err := filepath.WalkDir("../../../internal", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		file, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			receiver, ok := selector.X.(*ast.Ident)
			position, known := calls[selector.Sel.Name]
			if !ok || !known || (receiver.Name != "apperr" && receiver.Name != "response") || position >= len(call.Args) {
				return true
			}
			literal, ok := call.Args[position].(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				return true
			}
			english, err := strconv.Unquote(literal.Value)
			if err == nil && locale.Message(english, "") == english {
				t.Errorf("%s: no Nepali for %q", files.Position(literal.Pos()), english)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
