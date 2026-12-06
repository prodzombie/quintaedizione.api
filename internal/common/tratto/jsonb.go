package tratto

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"quintaedizione.api/internal/common"
)

// ============================================================================
// JSONB SUPPORT per Tratto e tipi correlati
// ============================================================================

// IncantesimoRefJSONB è un wrapper per []IncantesimoRef
type IncantesimoRefJSONB []IncantesimoRef

func (i IncantesimoRefJSONB) Value() (driver.Value, error) {
	if i == nil {
		return []byte("[]"), nil
	}
	data, err := json.Marshal(i)
	if err != nil {
		return nil, fmt.Errorf("IncantesimoRefJSONB.Value: %w", err)
	}
	return data, nil
}

func (i *IncantesimoRefJSONB) Scan(value interface{}) error {
	if value == nil {
		*i = IncantesimoRefJSONB{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("IncantesimoRefJSONB.Scan: tipo non supportato %T", value)
	}

	var result []IncantesimoRef
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("IncantesimoRefJSONB.Scan unmarshal: %w", err)
	}

	*i = result
	return nil
}

// AzioneRefJSONB è un wrapper per []AzioneRef
type AzioneRefJSONB []AzioneRef

func (a AzioneRefJSONB) Value() (driver.Value, error) {
	if a == nil {
		return []byte("[]"), nil
	}
	data, err := json.Marshal(a)
	if err != nil {
		return nil, fmt.Errorf("AzioneRefJSONB.Value: %w", err)
	}
	return data, nil
}

func (a *AzioneRefJSONB) Scan(value interface{}) error {
	if value == nil {
		*a = AzioneRefJSONB{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("AzioneRefJSONB.Scan: tipo non supportato %T", value)
	}

	var result []AzioneRef
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("AzioneRefJSONB.Scan unmarshal: %w", err)
	}

	*a = result
	return nil
}

// RisorseJSONB è un wrapper per []common.Risorsa
type RisorseJSONB []common.Risorsa

func (r RisorseJSONB) Value() (driver.Value, error) {
	if r == nil {
		return []byte("[]"), nil
	}
	data, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("RisorseJSONB.Value: %w", err)
	}
	return data, nil
}

func (r *RisorseJSONB) Scan(value interface{}) error {
	if value == nil {
		*r = RisorseJSONB{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("RisorseJSONB.Scan: tipo non supportato %T", value)
	}

	var result []common.Risorsa
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("RisorseJSONB.Scan unmarshal: %w", err)
	}

	*r = result
	return nil
}
