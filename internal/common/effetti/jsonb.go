package effetti

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"quintaedizione.api/internal/common"
)

// ============================================================================
// JSONB SUPPORT — Scan/Value per PostgreSQL
// Implementa database/sql/driver.Valuer e sql.Scanner
// ============================================================================

// EffettoJSONB è un wrapper per []Effetto che implementa Scan/Value
type EffettoJSONB []Effetto

func (e EffettoJSONB) Value() (driver.Value, error) {
	if e == nil {
		return []byte("[]"), nil
	}
	data, err := json.Marshal(e)
	if err != nil {
		return nil, fmt.Errorf("EffettoJSONB.Value: %w", err)
	}
	return data, nil
}

func (e *EffettoJSONB) Scan(value interface{}) error {
	if value == nil {
		*e = EffettoJSONB{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("EffettoJSONB.Scan: tipo non supportato %T", value)
	}

	var result []Effetto
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("EffettoJSONB.Scan unmarshal: %w", err)
	}

	*e = result
	return nil
}

// EffettoIncantesimoJSONB è un wrapper per []EffettoIncantesimo
type EffettoIncantesimoJSONB []EffettoIncantesimo

func (e EffettoIncantesimoJSONB) Value() (driver.Value, error) {
	if e == nil {
		return []byte("[]"), nil
	}
	data, err := json.Marshal(e)
	if err != nil {
		return nil, fmt.Errorf("EffettoIncantesimoJSONB.Value: %w", err)
	}
	return data, nil
}

func (e *EffettoIncantesimoJSONB) Scan(value interface{}) error {
	if value == nil {
		*e = EffettoIncantesimoJSONB{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("EffettoIncantesimoJSONB.Scan: tipo non supportato %T", value)
	}

	var result []EffettoIncantesimo
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("EffettoIncantesimoJSONB.Scan unmarshal: %w", err)
	}

	*e = result
	return nil
}

// AttaccoJSONB è un wrapper per []Attacco
type AttaccoJSONB []Attacco

func (a AttaccoJSONB) Value() (driver.Value, error) {
	if a == nil {
		return []byte("[]"), nil
	}
	data, err := json.Marshal(a)
	if err != nil {
		return nil, fmt.Errorf("AttaccoJSONB.Value: %w", err)
	}
	return data, nil
}

func (a *AttaccoJSONB) Scan(value interface{}) error {
	if value == nil {
		*a = AttaccoJSONB{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("AttaccoJSONB.Scan: tipo non supportato %T", value)
	}

	var result []Attacco
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("AttaccoJSONB.Scan unmarshal: %w", err)
	}

	*a = result
	return nil
}

// EffettoAttaccoJSONB è il oneOf Danno (array) | TiroSalvezzaEffetto
// (oggetto) del campo Attacco.effetto-attacco. A differenza degli altri
// oneOf del progetto non ha un campo discriminante nel JSON: la forma si
// riconosce dalla struttura (array vs oggetto) — un attacco "Tiro per
// colpire" ha un array di Danno, un attacco "Tiro salvezza" (es. il
// soffio di un drago) ha un oggetto TiroSalvezzaEffetto.
type EffettoAttaccoJSONB struct {
	Danni        []common.Danno
	TiroSalvezza *TiroSalvezzaEffetto
}

func (e EffettoAttaccoJSONB) MarshalJSON() ([]byte, error) {
	if e.TiroSalvezza != nil {
		return json.Marshal(e.TiroSalvezza)
	}
	if e.Danni != nil {
		return json.Marshal(e.Danni)
	}
	return []byte("[]"), nil
}

func (e *EffettoAttaccoJSONB) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return nil
	}
	if trimmed[0] == '[' {
		var danni []common.Danno
		if err := json.Unmarshal(data, &danni); err != nil {
			return fmt.Errorf("UnmarshalJSON EffettoAttaccoJSONB Danno: %w", err)
		}
		e.Danni = danni
		return nil
	}
	var tse TiroSalvezzaEffetto
	if err := json.Unmarshal(data, &tse); err != nil {
		return fmt.Errorf("UnmarshalJSON EffettoAttaccoJSONB TiroSalvezzaEffetto: %w", err)
	}
	e.TiroSalvezza = &tse
	return nil
}

func (e EffettoAttaccoJSONB) Value() (driver.Value, error) {
	data, err := json.Marshal(e)
	if err != nil {
		return nil, fmt.Errorf("EffettoAttaccoJSONB.Value: %w", err)
	}
	return data, nil
}

func (e *EffettoAttaccoJSONB) Scan(value interface{}) error {
	if value == nil {
		*e = EffettoAttaccoJSONB{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("EffettoAttaccoJSONB.Scan: tipo non supportato %T", value)
	}

	return e.UnmarshalJSON(data)
}

// CuraJSONB è un wrapper per []Cura
type CuraJSONB []Cura

func (c CuraJSONB) Value() (driver.Value, error) {
	if c == nil {
		return []byte("[]"), nil
	}
	data, err := json.Marshal(c)
	if err != nil {
		return nil, fmt.Errorf("CuraJSONB.Value: %w", err)
	}
	return data, nil
}

func (c *CuraJSONB) Scan(value interface{}) error {
	if value == nil {
		*c = CuraJSONB{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("CuraJSONB.Scan: tipo non supportato %T", value)
	}

	var result []Cura
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("CuraJSONB.Scan unmarshal: %w", err)
	}

	*c = result
	return nil
}
