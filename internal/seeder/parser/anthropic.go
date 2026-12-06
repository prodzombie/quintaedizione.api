package parser

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"quintaedizione.api/internal/seeder/extractor"
	"quintaedizione.api/internal/seeder/parser/prompts"
)

// AnthropicParser usa Claude per estrarre entità strutturate dal testo
type AnthropicParser struct {
	client *anthropic.Client
}

func NewAnthropicParser(apiKey string) *AnthropicParser {
	client := anthropic.NewClient(
		option.WithAPIKey(apiKey),
	)
	return &AnthropicParser{client: &client}
}

// ============================================================================
// INTERFACCIA Parser — implementata da AnthropicParser
// ============================================================================

// ParseChunk è il metodo generico per tipi non strutturati (LLM puro)
func (p *AnthropicParser) ParseChunk(
	ctx context.Context,
	tipo string,
	testo string,
) ([]ParsedEntity, error) {
	prompt, err := prompts.GetPrompt(tipo, testo)
	if err != nil {
		return nil, fmt.Errorf("ParseChunk GetPrompt: %w", err)
	}

	rawText, err := p.chiamaLLM(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("ParseChunk LLM: %w", err)
	}

	entities, err := parseJSONResponse(tipo, rawText)
	if err != nil {
		return nil, fmt.Errorf("ParseChunk parseJSON [%s]: %w — raw: %s",
			tipo, err, truncate(rawText, 200))
	}

	return entities, nil
}

// ParseMostroConBase usa rule-based pre-processing + LLM per i mostri
// datiBase contiene i dati già estratti dallo stat block (CA, caratteristiche, GS, ecc.)
func (p *AnthropicParser) ParseMostroConBase(
	ctx context.Context,
	testo string,
	datiBase map[string]interface{},
) ([]ParsedEntity, error) {
	// Costruisci il prompt con i dati base già estratti come contesto
	// Il LLM deve completare solo le parti non strutturate
	prompt := fmt.Sprintf(`
Hai già estratto automaticamente questi dati dallo stat block:
%s

Dal testo seguente estrai SOLO i dati mancanti:
1. "nome" — il nome del mostro (prima riga del blocco)
2. "tratti" — caratteristiche speciali passive (array di oggetti con id, nome, descrizione)
3. "attacchi" — attacchi con arma (array con id, nome, tipo, bonus, danno)
4. "azioni" — azioni speciali (array con id, nome, descrizione, tipo-azione)
5. "azioni-leggendarie" — se presenti (null altrimenti)
6. "descrizione" — eventuale testo descrittivo del mostro

Per ogni attacco specifica:
- "tipo": "Melee" o "Distanza"
- "bonus": numero intero (es: 5)
- "effetto-attacco": array con {tipo-di-danno, numero-di-dadi, tipo-di-dado}

Rispondi SOLO con un oggetto JSON (non array) contenente i campi mancanti.
Non ripetere i campi già estratti.

TESTO STAT BLOCK:
%s
`, mustMarshal(datiBase), testo)

	rawText, err := p.chiamaLLM(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("ParseMostroConBase LLM: %w", err)
	}

	// Il LLM restituisce un oggetto singolo, non un array
	datiLLM, err := parseJSONObject(rawText)
	if err != nil {
		return nil, fmt.Errorf("ParseMostroConBase parseJSON: %w — raw: %s",
			err, truncate(rawText, 200))
	}

	// Merge: datiBase + datiLLM (LLM ha precedenza per i campi che ha estratto)
	datiCompleti := mergeMaps(datiBase, datiLLM)

	// Genera ID dal nome
	id := ""
	if nome, ok := datiCompleti["nome"].(string); ok && nome != "" {
		id = generateID(nome)
		datiCompleti["id"] = id
	}

	return []ParsedEntity{{
		Tipo: "mostri",
		ID:   id,
		Dati: datiCompleti,
	}}, nil
}

// ParseIncantesimoConBase usa rule-based pre-processing + LLM per gli incantesimi
// datiBase contiene header già estratto (livello, scuola, tempo, gittata, componenti, durata)
func (p *AnthropicParser) ParseIncantesimoConBase(
	ctx context.Context,
	testo string,
	datiBase map[string]interface{},
) ([]ParsedEntity, error) {
	prompt := fmt.Sprintf(`
Hai già estratto automaticamente questi dati dall'header dell'incantesimo:
%s

Dal testo seguente estrai SOLO i dati mancanti:
1. "nome" — il nome dell'incantesimo
2. "descrizione" — il testo completo dell'incantesimo (tutte le regole)
3. "classi" — array dei nomi delle classi che possono usarlo (es: ["mago","stregone"])
4. "effetto-incantesimo" — array degli effetti per slot/livello (può essere array vuoto)
5. "bersaglio" — il bersaglio dell'incantesimo (es: "1 creatura", "punto scelto")
6. "tipo-area" — se presente: "sfera", "cono", "cubo", "linea" ecc. (null altrimenti)
7. "area" — se presente: {"valore": N, "unità-di-misura": "m"} (null altrimenti)

Le classi in minuscolo: mago, stregone, chierico, druido, bardo,
paladino, ranger, warlock, artificiere.

Rispondi SOLO con un oggetto JSON (non array) contenente i campi mancanti.
Non ripetere i campi già estratti.

TESTO INCANTESIMO:
%s
`, mustMarshal(datiBase), testo)

	rawText, err := p.chiamaLLM(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("ParseIncantesimoConBase LLM: %w", err)
	}

	datiLLM, err := parseJSONObject(rawText)
	if err != nil {
		return nil, fmt.Errorf("ParseIncantesimoConBase parseJSON: %w — raw: %s",
			err, truncate(rawText, 200))
	}

	datiCompleti := mergeMaps(datiBase, datiLLM)

	id := ""
	if nome, ok := datiCompleti["nome"].(string); ok && nome != "" {
		id = generateID(nome)
		datiCompleti["id"] = id
	}

	return []ParsedEntity{{
		Tipo: "incantesimi",
		ID:   id,
		Dati: datiCompleti,
	}}, nil
}

// ============================================================================
// HELPER PRIVATI
// ============================================================================

// chiamaLLM è il metodo base che chiama l'API Anthropic
func (p *AnthropicParser) chiamaLLM(ctx context.Context, prompt string) (string, error) {
	msg, err := p.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeOpus4_6,
		MaxTokens: 8096,
		System: []anthropic.TextBlockParam{
			{Text: prompts.SystemPrompt},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(
				anthropic.NewTextBlock(prompt),
			),
		},
	})
	if err != nil {
		return "", fmt.Errorf("chiamaLLM API: %w", err)
	}

	for _, block := range msg.Content {
		if block.Type == "text" {
			if block.Text == "" {
				return "", fmt.Errorf("chiamaLLM: risposta vuota dal LLM")
			}
			return block.Text, nil
		}
	}

	return "", fmt.Errorf("chiamaLLM: nessun blocco testo nella risposta")
}

// parseJSONResponse parsa la risposta del LLM come array di entità
func parseJSONResponse(tipo string, raw string) ([]ParsedEntity, error) {
	cleaned := extractJSON(raw)

	var rawEntities []map[string]interface{}
	if err := json.Unmarshal([]byte(cleaned), &rawEntities); err != nil {
		return nil, fmt.Errorf("unmarshal array: %w", err)
	}

	entities := make([]ParsedEntity, 0, len(rawEntities))
	for _, raw := range rawEntities {
		id, _ := raw["id"].(string)
		if id == "" {
			if nome, ok := raw["nome"].(string); ok && nome != "" {
				id = generateID(nome)
				raw["id"] = id
			}
		}

		entities = append(entities, ParsedEntity{
			Tipo: tipo,
			ID:   id,
			Dati: raw,
		})
	}

	return entities, nil
}

// parseJSONObject parsa la risposta del LLM come oggetto singolo
func parseJSONObject(raw string) (map[string]interface{}, error) {
	cleaned := extractJSON(raw)

	var obj map[string]interface{}
	if err := json.Unmarshal([]byte(cleaned), &obj); err != nil {
		return nil, fmt.Errorf("unmarshal object: %w", err)
	}

	return obj, nil
}

// extractJSON rimuove i blocchi markdown ```json ... ``` se presenti
func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```json") {
		s = strings.TrimPrefix(s, "```json")
		if idx := strings.LastIndex(s, "```"); idx != -1 {
			s = s[:idx]
		}
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
		if idx := strings.LastIndex(s, "```"); idx != -1 {
			s = s[:idx]
		}
	}
	return strings.TrimSpace(s)
}

// mergeMaps unisce due mappe — la seconda ha precedenza sulla prima
// per i campi in comune non vuoti
func mergeMaps(base, override map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{}, len(base)+len(override))

	// Copia base
	for k, v := range base {
		result[k] = v
	}

	// Override: sovrascrive solo campi non vuoti
	for k, v := range override {
		if v == nil {
			continue
		}
		// Non sovrascrivere con array vuoti
		if arr, ok := v.([]interface{}); ok && len(arr) == 0 {
			if _, exists := result[k]; exists {
				continue
			}
		}
		// Non sovrascrivere con stringhe vuote
		if s, ok := v.(string); ok && s == "" {
			continue
		}
		// Ignora i campi interni di debug (prefisso _)
		if strings.HasPrefix(k, "_") {
			continue
		}
		result[k] = v
	}

	return result
}

// generateID genera un ID slug dal nome
func generateID(nome string) string {
	id := strings.ToLower(nome)
	replacements := [][2]string{
		{" ", "-"}, {"'", ""}, {"'", ""},
		{"à", "a"}, {"è", "e"}, {"é", "e"},
		{"ì", "i"}, {"ò", "o"}, {"ù", "u"},
		{",", ""}, {".", ""}, {"(", ""}, {")", ""},
	}
	for _, r := range replacements {
		id = strings.ReplaceAll(id, r[0], r[1])
	}
	return id + "-dnd-2024"
}

// mustMarshal serializza in JSON ignorando gli errori (usato nei prompt)
func mustMarshal(v interface{}) string {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(data)
}

// getString estrae una stringa da una mappa
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// truncate tronca una stringa a n caratteri
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// Verifica a compile-time che AnthropicParser implementi Parser
var _ Parser = (*AnthropicParser)(nil)

// ============================================================================
// VERIFICA IMPORT extractor — usato per ParseStatBlock e ParseIncantesimoHeader
// Il package extractor espone queste funzioni nel file pdf.go
// ============================================================================

// Alias per comodità — evita import diretto nei metodi sopra
var (
	_ = extractor.ParseStatBlock          // verifica che esista
	_ = extractor.ParseIncantesimoHeader  // verifica che esista
)