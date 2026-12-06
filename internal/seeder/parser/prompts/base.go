package prompts

import "fmt"

// SystemPrompt è il prompt di sistema comune a tutte le chiamate
const SystemPrompt = `Sei un esperto di D&D 5e 2024 (Player's Handbook 2024).
Il tuo compito è estrarre dati strutturati da testo del System Reference Document (SRD).
Rispondi SEMPRE e SOLO con un array JSON valido, senza preamble, senza markdown, senza spiegazioni.
Se nel testo non trovi entità del tipo richiesto, rispondi con un array vuoto: []
I valori numerici devono essere numeri, non stringhe.
Gli array vuoti devono essere [] non null.
I campi opzionali assenti devono essere omessi, non inclusi come null.`

// GetPrompt restituisce il prompt per il tipo specificato
func GetPrompt(tipo string, testo string) (string, error) {
    switch tipo {
    case "incantesimi":
        return IncantesimiPrompt(testo), nil
    case "mostri":
        return MostriPrompt(testo), nil
    case "specie":
        return SpeciePrompt(testo), nil
    case "classi":
        return ClassiPrompt(testo), nil
    case "background":
        return BackgroundPrompt(testo), nil
    case "talenti":
        return TalentiPrompt(testo), nil
    case "condizioni":
        return CondizioniPrompt(testo), nil
    case "maestrie":
        return MaestriePrompt(testo), nil
    case "oggetti":
        return OggettiPrompt(testo), nil
    case "regole":
        return RegolePrompt(testo), nil
    default:
        return "", fmt.Errorf("tipo non supportato: %s", tipo)
    }
}