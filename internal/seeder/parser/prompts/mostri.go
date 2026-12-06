package prompts

import "fmt"

func MostriPrompt(testo string) string {
    return fmt.Sprintf(`
Dal seguente testo del SRD di D&D 5e 2024, estrai tutti i mostri/creature presenti.
Per ogni mostro restituisci un oggetto JSON con questa struttura ESATTA:

{
  "id": "nome-mostro-dnd-2024",
  "nome": "Nome Mostro",
  "tipo-creatura": "Bestia",
  "sotto-tipo": null,
  "taglia": "Media",
  "allineamento": "Neutrale",
  "classe-armatura": 12,
  "modificatore-iniziativa": 0,
  "grado-sfida": 1,
  "bonus-competenza": 2,
  "descrizione": null,
  "documentazione-di-riferimento": "DND 2024",
  "velocità": [
    {"tipo": "Corsa", "valore": 9, "unità-di-misura": "m"}
  ],
  "caratteristiche": [
    {"caratteristica": "Forza", "valore": 10, "modificatore": 0, "tiro-salvezza": null}
  ],
  "abilità": [],
  "resistenze": [],
  "immunità": [],
  "vulnerabilità": [],
  "sensi": [],
  "linguaggi": [],
  "punti-esperienza": [{"valore": 100}],
  "tratti": [],
  "attacchi": [],
  "azioni": [],
  "risorse": []
}

Note importanti:
- Tipo creatura: Aberrazione, Bestia, Costrutto, Draghetto, Elementale, Fata, Folletto, Gigante, Umanoide, Mostruosità, Melma, Non Morto, Pianta, Celeste, Demonio, Diavolo
- Taglia: Minuscola, Piccola, Media, Grande, Enorme, Gargantuesca
- Le velocità sono in METRI (piedi × 0.3, arrotonda a 1.5)
- I modificatori di caratteristica: (valore - 10) / 2 arrotondato per difetto
- Il bonus competenza dipende dal GS: GS 0-4=+2, 5-8=+3, 9-12=+4, 13-16=+5, 17-20=+6, 21-24=+7, 25-28=+8, 29-30=+9

TESTO DA ANALIZZARE:
%s

Rispondi SOLO con l'array JSON dei mostri trovati.`, testo)
}