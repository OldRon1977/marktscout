// Package sprachmodell bindet Sprachmodelle von Anthropic, OpenAI und Google an.
// Die Anbindung ist optional: Ohne Schlüssel arbeitet das Programm vollständig weiter.
package sprachmodell

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Anbieter eines Sprachmodells.
type Anbieter string

const (
	Anthropic Anbieter = "anthropic"
	OpenAI    Anbieter = "openai"
	Google    Anbieter = "google"
)

// Anbieterliste in der Reihenfolge der Oberfläche.
var Anbieterliste = []Anbieter{Anthropic, OpenAI, Google}

// Gueltig meldet, ob a ein bekannter Anbieter ist.
func (a Anbieter) Gueltig() bool { return a == Anthropic || a == OpenAI || a == Google }

// Umgebungsvariablen, aus denen der Schlüssel gelesen wird, wenn keiner eingetragen ist.
var Umgebung = map[Anbieter][]string{
	Anthropic: {"ANTHROPIC_API_KEY"},
	OpenAI:    {"OPENAI_API_KEY"},
	Google:    {"GEMINI_API_KEY", "GOOGLE_API_KEY"},
}

// SchluesselAusUmgebung liefert den Schlüssel aus der Umgebung und den Namen der Variable.
func SchluesselAusUmgebung(a Anbieter) (wert, variable string) {
	for _, v := range Umgebung[a] {
		if w := strings.TrimSpace(os.Getenv(v)); w != "" {
			return w, v
		}
	}
	return "", ""
}

// StandardModell je Anbieter. Bei OpenAI und Google wird ohne Angabe aus der
// Modellliste des Anbieters gewählt (siehe WaehleStandard).
var StandardModell = map[Anbieter]string{Anthropic: "claude-opus-5-5"}

// Einstellung für den Zugang.
type Einstellung struct {
	Anbieter   Anbieter
	Modell     string
	Schluessel string
}

// Modell beantwortet eine Anfrage mit Systemanweisung und Text.
type Modell interface {
	Frage(ctx context.Context, system, text string) (string, error)
	Name() string
}

// Fehler.
var (
	ErrKeinSchluessel = errors.New("sprachmodell: kein API-Schlüssel")
	ErrAbgelehnt      = errors.New("sprachmodell: Anfrage abgelehnt")
)

// Mindestabstand zwischen zwei Anfragen je Anbieter (kostenlose Kontingente erlauben
// wenige Anfragen je Minute).
const Abstand = 4 * time.Second

var (
	drosselMu sync.Mutex
	naechste  = map[Anbieter]time.Time{}
)

func drossle(ctx context.Context, a Anbieter) error {
	drosselMu.Lock()
	start := naechste[a]
	if start.Before(time.Now()) {
		start = time.Now()
	}
	naechste[a] = start.Add(Abstand)
	drosselMu.Unlock()
	if d := time.Until(start); d > 0 {
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
	return nil
}

// Neu erzeugt den Zugang. Fehlt das Modell, wird bei Anthropic das Standardmodell
// verwendet, bei OpenAI und Google aus der Modellliste gewählt.
func Neu(ctx context.Context, e Einstellung) (Modell, error) {
	if !e.Anbieter.Gueltig() {
		return nil, fmt.Errorf("sprachmodell: Anbieter %q unbekannt", e.Anbieter)
	}
	if e.Schluessel == "" {
		return nil, ErrKeinSchluessel
	}
	if e.Modell == "" {
		if m, ok := StandardModell[e.Anbieter]; ok {
			e.Modell = m
		} else {
			liste, err := Modelle(ctx, e)
			if err != nil {
				return nil, err
			}
			if e.Modell = WaehleStandard(e.Anbieter, liste); e.Modell == "" {
				return nil, fmt.Errorf("sprachmodell: kein passendes Modell gefunden, bitte in den Einstellungen wählen")
			}
		}
	}
	switch e.Anbieter {
	case Anthropic:
		c := anthropic.NewClient(option.WithAPIKey(e.Schluessel))
		return &claude{c: c, modell: e.Modell}, nil
	case OpenAI:
		return &openai{schluessel: e.Schluessel, modell: e.Modell}, nil
	}
	return &gemini{schluessel: e.Schluessel, modell: e.Modell}, nil
}

var (
	geminiStandard = regexp.MustCompile(`^gemini-(\d+(?:\.\d+)?)-flash$`)
	openaiStandard = regexp.MustCompile(`^gpt-(\d+(?:\.\d+)?)-mini$`)
)

// WaehleStandard wählt aus einer Modellliste das neueste allgemeine, günstige Modell:
// Google „gemini-X-flash“, OpenAI „gpt-X-mini“. Leer, wenn keins passt.
func WaehleStandard(a Anbieter, liste []string) string {
	var muster *regexp.Regexp
	switch a {
	case Google:
		muster = geminiStandard
	case OpenAI:
		muster = openaiStandard
	case Anthropic:
		return StandardModell[Anthropic]
	}
	beste, besteVersion := "", -1.0
	for _, m := range liste {
		if t := muster.FindStringSubmatch(m); t != nil {
			var v float64
			fmt.Sscanf(t[1], "%g", &v)
			if v > besteVersion {
				beste, besteVersion = m, v
			}
		}
	}
	return beste
}

// Modelle liefert die Modelle, die der Schlüssel nutzen kann, sortiert.
func Modelle(ctx context.Context, e Einstellung) ([]string, error) {
	if e.Schluessel == "" {
		return nil, ErrKeinSchluessel
	}
	var aus []string
	switch e.Anbieter {
	case Anthropic:
		c := anthropic.NewClient(option.WithAPIKey(e.Schluessel))
		iter := c.Models.ListAutoPaging(ctx, anthropic.ModelListParams{})
		for iter.Next() {
			aus = append(aus, iter.Current().ID)
		}
		if err := iter.Err(); err != nil {
			return nil, fehlerText(err)
		}
	case OpenAI:
		var ant struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := httpJSON(ctx, http.MethodGet, "https://api.openai.com/v1/models", map[string]string{"Authorization": "Bearer " + e.Schluessel}, nil, &ant); err != nil {
			return nil, err
		}
		for _, m := range ant.Data {
			if strings.HasPrefix(m.ID, "gpt-") || strings.HasPrefix(m.ID, "o") {
				aus = append(aus, m.ID)
			}
		}
	case Google:
		var ant struct {
			Models []struct {
				Name    string   `json:"name"`
				Methods []string `json:"supportedGenerationMethods"`
			} `json:"models"`
		}
		if err := httpJSON(ctx, http.MethodGet, "https://generativelanguage.googleapis.com/v1beta/models?pageSize=1000", map[string]string{"x-goog-api-key": e.Schluessel}, nil, &ant); err != nil {
			return nil, err
		}
		for _, m := range ant.Models {
			for _, x := range m.Methods {
				if x == "generateContent" {
					aus = append(aus, strings.TrimPrefix(m.Name, "models/"))
					break
				}
			}
		}
	default:
		return nil, fmt.Errorf("sprachmodell: Anbieter %q unbekannt", e.Anbieter)
	}
	sort.Strings(aus)
	return aus, nil
}

// --- Anthropic (offizielles Go-SDK) ---

type claude struct {
	c      anthropic.Client
	modell string
}

func (m *claude) Name() string { return string(Anthropic) + "/" + m.modell }

func (m *claude) Frage(ctx context.Context, system, text string) (string, error) {
	if err := drossle(ctx, Anthropic); err != nil {
		return "", err
	}
	params := anthropic.BetaMessageNewParams{
		Model:     m.modell,
		MaxTokens: 16000,
		System:    []anthropic.BetaTextBlockParam{{Text: system}},
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(text))},
	}
	// Server-seitiger Ersatz bei Ablehnung durch die Sicherheitsprüfung des Modells;
	// gilt nur für die Modelle, die ihn annehmen.
	if ersatzFaehig(m.modell) {
		params.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		params.Fallbacks = anthropic.BetaFallbacksParamOfDefault()
	}
	resp, err := m.c.Beta.Messages.New(ctx, params)
	if err != nil {
		return "", fehlerText(err)
	}
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		return "", ErrAbgelehnt
	}
	var b strings.Builder
	for _, block := range resp.Content {
		if t, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			b.WriteString(t.Text)
		}
	}
	return strings.TrimSpace(b.String()), nil
}

// ersatzFaehig: Modelle, die den Parameter „fallbacks“ annehmen.
func ersatzFaehig(modell string) bool {
	switch modell {
	case "claude-opus-5-5", "claude-opus-5", "claude-fable-5-2", "claude-fable-5-1", "claude-sonnet-5-5":
		return true
	}
	return false
}

// fehlerText macht aus Fehlern des SDK eine kurze Meldung ohne Schlüssel.
func fehlerText(err error) error {
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return fmt.Errorf("sprachmodell: Schlüssel abgelehnt (HTTP %d)", apiErr.StatusCode)
		case http.StatusNotFound:
			return fmt.Errorf("sprachmodell: Modell unbekannt (HTTP 404)")
		case http.StatusTooManyRequests:
			return fmt.Errorf("sprachmodell: Anfragelimit erreicht (HTTP 429)")
		}
		return fmt.Errorf("sprachmodell: HTTP %d", apiErr.StatusCode)
	}
	return err
}

// --- HTTP für OpenAI und Google ---

var httpClient = &http.Client{Timeout: 3 * time.Minute}

// httpJSON sendet eine Anfrage und liest die JSON-Antwort. Bei 429 und 5xx wird bis zu
// zweimal wiederholt. Fehlermeldungen enthalten nie den Schlüssel.
func httpJSON(ctx context.Context, methode, adresse string, kopf map[string]string, daten, ziel any) error {
	var body []byte
	if daten != nil {
		var err error
		if body, err = json.Marshal(daten); err != nil {
			return err
		}
	}
	var letzter error
	for versuch := 0; versuch < 3; versuch++ {
		if versuch > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(versuch*20) * time.Second):
			}
		}
		req, err := http.NewRequestWithContext(ctx, methode, adresse, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		for k, v := range kopf {
			req.Header.Set(k, v)
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			letzter = fmt.Errorf("sprachmodell: Verbindung: %w", errors.Unwrap(err))
			continue
		}
		roh, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		resp.Body.Close()
		switch {
		case resp.StatusCode == http.StatusOK:
			if err := json.Unmarshal(roh, ziel); err != nil {
				return fmt.Errorf("sprachmodell: Antwort nicht lesbar: %w", err)
			}
			return nil
		case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
			letzter = fmt.Errorf("sprachmodell: HTTP %d%s", resp.StatusCode, meldung(roh))
			continue
		case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
			return fmt.Errorf("sprachmodell: Schlüssel abgelehnt (HTTP %d)", resp.StatusCode)
		default:
			return fmt.Errorf("sprachmodell: HTTP %d%s", resp.StatusCode, meldung(roh))
		}
	}
	return letzter
}

// meldung liest error.message aus einer Fehlerantwort (OpenAI und Google).
func meldung(roh []byte) string {
	var f struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(roh, &f) == nil && f.Error.Message != "" {
		m := f.Error.Message
		if r := []rune(m); len(r) > 200 {
			m = string(r[:200]) + "…"
		}
		return ": " + m
	}
	return ""
}

type openai struct{ schluessel, modell string }

func (m *openai) Name() string { return string(OpenAI) + "/" + m.modell }

func (m *openai) Frage(ctx context.Context, system, text string) (string, error) {
	if err := drossle(ctx, OpenAI); err != nil {
		return "", err
	}
	anf := map[string]any{
		"model": m.modell,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": text},
		},
	}
	var ant struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
				Refusal string `json:"refusal"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := httpJSON(ctx, http.MethodPost, "https://api.openai.com/v1/chat/completions",
		map[string]string{"Authorization": "Bearer " + m.schluessel}, anf, &ant); err != nil {
		return "", err
	}
	if len(ant.Choices) == 0 {
		return "", fmt.Errorf("sprachmodell: leere Antwort")
	}
	if ant.Choices[0].Message.Refusal != "" {
		return "", ErrAbgelehnt
	}
	return strings.TrimSpace(ant.Choices[0].Message.Content), nil
}

type gemini struct{ schluessel, modell string }

func (m *gemini) Name() string { return string(Google) + "/" + m.modell }

func (m *gemini) Frage(ctx context.Context, system, text string) (string, error) {
	if err := drossle(ctx, Google); err != nil {
		return "", err
	}
	teil := func(t string) map[string]any { return map[string]any{"parts": []map[string]string{{"text": t}}} }
	anf := map[string]any{
		"systemInstruction": teil(system),
		"contents":          []map[string]any{{"role": "user", "parts": []map[string]string{{"text": text}}}},
	}
	var ant struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
			FinishReason string `json:"finishReason"`
		} `json:"candidates"`
		PromptFeedback struct {
			BlockReason string `json:"blockReason"`
		} `json:"promptFeedback"`
	}
	adresse := "https://generativelanguage.googleapis.com/v1beta/models/" + m.modell + ":generateContent"
	if err := httpJSON(ctx, http.MethodPost, adresse, map[string]string{"x-goog-api-key": m.schluessel}, anf, &ant); err != nil {
		return "", err
	}
	if ant.PromptFeedback.BlockReason != "" || len(ant.Candidates) == 0 {
		return "", ErrAbgelehnt
	}
	var b strings.Builder
	for _, p := range ant.Candidates[0].Content.Parts {
		b.WriteString(p.Text)
	}
	if b.Len() == 0 && ant.Candidates[0].FinishReason == "SAFETY" {
		return "", ErrAbgelehnt
	}
	return strings.TrimSpace(b.String()), nil
}
