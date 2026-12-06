package condizioni

import "errors"

var (
    ErrCondizioneNotFound  = errors.New("condizione non trovata")
    ErrCondizioneIDMissing = errors.New("id condizione mancante")
)