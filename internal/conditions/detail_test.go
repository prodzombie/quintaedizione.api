//go:build e2e

package conditions_test

import (
	"testing"

	"github.com/prodzombie/quintaedizione.api/internal/testutil/sliceacceptance"
)

func TestDetail(t *testing.T) {
	sliceacceptance.Run(t, newSliceRouter)
}
