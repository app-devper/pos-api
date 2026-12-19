package repositories

import (
	"encoding/json"
	"testing"

	"pos/app/domain/request"
)

func TestDrugTypeIsStoredAndReturned(t *testing.T) {
	var req request.RequestDrugInfo
	if err := json.Unmarshal([]byte(`{"genericName":"Paracetamol","drugType":"ยาสามัญประจำบ้าน"}`), &req); err != nil {
		t.Fatal(err)
	}

	stored := toEntityDrugInfo(&req)
	out, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}

	var back map[string]any
	if err := json.Unmarshal(out, &back); err != nil {
		t.Fatal(err)
	}
	if back["drugType"] != "ยาสามัญประจำบ้าน" {
		t.Fatalf("drugType = %v, want it kept from the request", back["drugType"])
	}
}
