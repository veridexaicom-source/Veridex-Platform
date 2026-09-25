package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/store"
)

type reasonStoreStub struct {
	results []store.PrincipalValidationResult
}

func (s reasonStoreStub) ValidatePrincipalResults(context.Context, uuid.UUID, []store.PrincipalRef) ([]store.PrincipalValidationResult, error) {
	return s.results, nil
}

func TestInternalPrincipalsValidateCarriesReason(t *testing.T) {
	tenantID := uuid.New()
	body := []byte(`{"tenant_id":"` + tenantID.String() + `","principals":[{"type":"USER","key":"x"}]}`)
	req := httptest.NewRequest("POST", "/internal/v1/principals/validate", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	NewInternalPrincipalsHandler(reasonStoreStub{results: []store.PrincipalValidationResult{{Reason: store.PrincipalReasonDeactivated}}}).Validate(rec, req)

	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var got validatePrincipalsResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 1 || got.Results[0].Valid || got.Results[0].Reason != store.PrincipalReasonDeactivated {
		t.Fatalf("results = %+v, want invalid deactivated verdict", got.Results)
	}
}
