package oggetti_test

import (
	"context"
	"testing"

	"quintaedizione.api/internal/oggetti"

	"github.com/stretchr/testify/mock"
)

func BenchmarkService_GetOggetti(b *testing.B) {
	mockRepo := new(MockRepository)
	svc := oggetti.NewService(mockRepo)
	ctx := context.Background()

	oggettiList := make([]oggetti.Oggetto, 20)
	for i := range oggettiList {
		oggettiList[i] = oggetti.Oggetto{
			ID:          "bench-oggetto",
			Nome:        "Oggetto Benchmark",
			TipoOggetto: oggetti.TipoOggettoArma,
			Rarita:      oggetti.RaritaComune,
			Quantita:    1,
		}
	}

	mockRepo.On("GetOggetti", ctx, mock.AnythingOfType("oggetti.OggettiFilters")).
		Return(oggettiList, 100, nil)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _, _ = svc.GetOggetti(ctx, oggetti.OggettiFilters{Limit: 20, Offset: 0})
	}
}

func BenchmarkService_GetOggettoByID(b *testing.B) {
	mockRepo := new(MockRepository)
	svc := oggetti.NewService(mockRepo)
	ctx := context.Background()

	result := &oggetti.Oggetto{
		ID:          "bench-item",
		Nome:        "Oggetto Benchmark",
		TipoOggetto: oggetti.TipoOggettoArmatura,
	}

	mockRepo.On("GetOggettoByID", ctx, "bench-item").
		Return(result, nil)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = svc.GetOggettoByID(ctx, "bench-item")
	}
}
