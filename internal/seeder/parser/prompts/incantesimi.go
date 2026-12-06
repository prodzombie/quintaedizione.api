package prompts

import "fmt"

func IncantesimiPrompt(testo string) string {
    return fmt.Sprintf(`
Dal seguente testo del SRD di D&D 5e 2024, estrai tutti gli incantesimi presenti.
Per ogni incantesimo restituisci un oggetto JSON con questa struttura ESATTA:

{
  "id": "nome-incantesimo-dnd-2024",
  "nome": "Nome Incantesimo",
  "livello": 0,
  "scuola-di-magia": "Evocazione",
  "tempo-di-lancio": "1 azione",
  "durata": "Istantanea",
  "concentrazione": false,
  "rituale": false,
  "componenti": ["V", "S"],
  "componenti-materiali": "descrizione materiali se presenti",
  "gittata": {
    "distanza-minima": 0,
    "distanza-massima": 18,
    "unità-di-misura": "m"
  },
  "bersaglio": "1 creatura",
  "tipo-area": null,
  "area": null,
  "descrizione": "Testo completo dell'incantesimo",
  "classi": ["mago", "stregone"],
  "documentazione-di-riferimento": "DND 2024",
  "effetto-incantesimo": []
}

Note importanti:
- Il livello 0 indica un trucchetto
- La scuola deve essere una di: Abiurazione, Divinazione, Evocazione, Invocazione, Necromanzia, Illusionismo, Transmutazione, Incantamento
- I componenti sono array di stringhe: "V" (verbale), "S" (somatico), "M" (materiale)
- Le distanze sono in METRI (moltiplica i piedi per 0.3)
- "tipo-area" può essere: linea, cono, cubo, sfera, cilindro, emanazione, oppure null
- Le classi in minuscolo: mago, stregone, chierico, druido, bardo, paladino, ranger, warlock, artificiere

TESTO DA ANALIZZARE:
%s

Rispondi SOLO con l'array JSON degli incantesimi trovati.`, testo)
}