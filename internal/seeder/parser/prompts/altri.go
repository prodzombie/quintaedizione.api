package prompts

import "fmt"

func SpeciePrompt(testo string) string {
    return fmt.Sprintf(`
Dal seguente testo del SRD di D&D 5e 2024, estrai tutte le specie/razze presenti.
Struttura JSON richiesta per ogni specie:
{
  "id": "nome-specie-dnd-2024",
  "nome": "Nome Specie",
  "tipo": "Umanoide",
  "taglia": "Media",
  "dettaglio-taglia": "1,50 - 1,80 mt",
  "descrizione": "...",
  "documentazione-di-riferimento": "DND 2024",
  "velocità": [{"tipo": "Corsa", "valore": 9, "unità-di-misura": "m"}],
  "lingua": [{"id-lingua": "comune"}],
  "tratti": [],
  "lignaggio": []
}

Le velocità sono in METRI.

TESTO:
%s

Rispondi SOLO con l'array JSON.`, testo)
}

func ClassiPrompt(testo string) string {
    return fmt.Sprintf(`
Dal seguente testo del SRD di D&D 5e 2024, estrai tutte le classi presenti.
Struttura JSON richiesta per ogni classe:
{
  "id": "nome-classe-dnd-2024",
  "nome": "Nome Classe",
  "dado-vita": "d10",
  "descrizione": "...",
  "documentazione-di-riferimento": "DND 2024",
  "elenco-sottoclassi": [],
  "equipaggiamento-di-partenza": {
    "opzione-b": {"quantità": 175, "valuta": {"tipo-moneta": "mo", "valore-in-monete-oro": 1}}
  },
  "proprietà-di-classe": []
}

TESTO:
%s

Rispondi SOLO con l'array JSON.`, testo)
}

func BackgroundPrompt(testo string) string {
    return fmt.Sprintf(`
Dal seguente testo del SRD di D&D 5e 2024, estrai tutti i background presenti.
Struttura JSON richiesta per ogni background:
{
  "id": "nome-background-dnd-2024",
  "nome": "Nome Background",
  "documentazione-di-riferimento": "DND 2024",
  "caratteristiche-associate": ["Intelligenza", "Saggezza"],
  "competenza-abilità": ["Intuizione", "Religione"],
  "competenza-utensili": [],
  "equipaggiamento": {
    "opzione-b": {"quantità": 50, "valuta": {"tipo-moneta": "mo", "valore-in-monete-oro": 1}}
  }
}

TESTO:
%s

Rispondi SOLO con l'array JSON.`, testo)
}

func TalentiPrompt(testo string) string {
    return fmt.Sprintf(`
Dal seguente testo del SRD di D&D 5e 2024, estrai tutti i talenti presenti.
Struttura JSON richiesta per ogni talento:
{
  "id": "nome-talento-dnd-2024",
  "nome": "Nome Talento",
  "categoria": "Origine",
  "sotto-categoria": null,
  "ripetibile": false,
  "prerequisiti": [],
  "descrizione": "...",
  "documentazione-di-riferimento": "DND 2024",
  "benefici": []
}

La categoria è una di: Origine, Generale, Dono Epico

TESTO:
%s

Rispondi SOLO con l'array JSON.`, testo)
}

func CondizioniPrompt(testo string) string {
    return fmt.Sprintf(`
Dal seguente testo del SRD di D&D 5e 2024, estrai tutte le condizioni presenti.
Struttura JSON richiesta per ogni condizione:
{
  "id": "nome-condizione-dnd-2024",
  "nome": {
    "categoria": "Condizione",
    "tipo-di-condizione": "Nome Condizione"
  },
  "descrizione": "Descrizione completa degli effetti della condizione",
  "documentazione-di-riferimento": "DND 2024",
  "effetto": []
}

TESTO:
%s

Rispondi SOLO con l'array JSON.`, testo)
}

func MaestriePrompt(testo string) string {
    return fmt.Sprintf(`
Dal seguente testo del SRD di D&D 5e 2024, estrai tutte le maestrie delle armi.
Struttura JSON richiesta per ogni maestria:
{
  "id": "nome-maestria-dnd-2024",
  "nome": "Nome Maestria",
  "descrizione": "Descrizione completa dell'effetto della maestria",
  "documentazione-di-riferimento": "DND 2024",
  "armi": [],
  "effetto": {}
}

TESTO:
%s

Rispondi SOLO con l'array JSON.`, testo)
}

func OggettiPrompt(testo string) string {
    return fmt.Sprintf(`
Dal seguente testo del SRD di D&D 5e 2024, estrai tutti gli oggetti/equipaggiamenti presenti.
Struttura JSON richiesta per ogni oggetto:
{
  "id": "nome-oggetto-dnd-2024",
  "nome": "Nome Oggetto",
  "tipo-oggetto": "Arma",
  "descrizione": null,
  "quantita": 1,
  "rarita": "Comune",
  "documentazione-di-riferimento": "DND 2024"
}

tipo-oggetto è uno di: Utensile, Armatura, Arma, FocusIncantesimo, AttrezzaturaAvventuriero, CiboBevandeAlloggio, CavalcaturaVeicolo
rarita è uno di: Comune, Non Comune, Raro, Molto Raro, Leggendario, Artefatto

TESTO:
%s

Rispondi SOLO con l'array JSON.`, testo)
}

func RegolePrompt(testo string) string {
    return fmt.Sprintf(`
Dal seguente testo del SRD di D&D 5e 2024, estrai tutte le regole di gioco presenti.
Struttura JSON richiesta per ogni regola:
{
  "id": "nome-regola-dnd-2024",
  "nome": "Nome Regola",
  "descrizione": "Testo completo della regola",
  "documentazione-di-riferimento": "DND 2024"
}

TESTO:
%s

Rispondi SOLO con l'array JSON.`, testo)
}