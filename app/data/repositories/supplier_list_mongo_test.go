package repositories

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"pos/app/domain/request"
	"pos/db"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func newSupplierFixture(t *testing.T) ISupplier {
	t.Helper()
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		t.Skip("MONGO_TEST_URI not set")
	}
	ctx := context.Background()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	pos := client.Database(fmt.Sprintf("pos_supplier_test_%d", time.Now().UnixNano()))
	t.Cleanup(func() {
		_ = pos.Drop(ctx)
		_ = client.Disconnect(ctx)
	})
	return NewSupplierEntity(&db.Resource{Client: client, PosDb: pos})
}

// The shop's own profile is stored in the suppliers collection, keyed by its
// clientId; it is not a supplier, and the list offered it as one (to pick on
// a receipt, to edit and to delete).
func TestSupplierListLeavesOutTheShopProfile(t *testing.T) {
	repo := newSupplierFixture(t)
	if _, err := repo.CreateOrUpdateSupplierByClientId("client-1", request.Supplier{Name: "ร้านของฉัน", Address: "กทม"}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateSupplier(request.Supplier{Name: "ผู้ขาย ก", Address: "กทม"}); err != nil {
		t.Fatal(err)
	}

	items, err := repo.GetSuppliers()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Name != "ผู้ขาย ก" {
		t.Fatalf("GetSuppliers = %+v, want only ผู้ขาย ก", items)
	}
}
