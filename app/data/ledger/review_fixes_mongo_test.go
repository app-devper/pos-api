package ledger

import (
	"context"
	"testing"

	"pos/app/data/entities"
	"pos/app/domain/constant"
	"pos/app/domain/request"

	"go.mongodb.org/mongo-driver/bson"
)

// A Line cancelled on its own keeps its reason and canceller when the whole
// Order is cancelled later: the Order's cancel is about the Lines still
// standing.
func TestCancelOrderKeepsTheRecordOfALineCancelledBefore(t *testing.T) {
	f := newFixture(t)
	f.priced(f.tab, 10)
	sold, err := f.ledger.Sell(context.Background(), f.sale("s1", 100,
		request.SaleLine{Quantity: 1}, request.SaleLine{Quantity: 2}))
	if err != nil {
		t.Fatal(err)
	}
	first := sold.Lines[0].Id
	if err := f.ledger.CancelLine(context.Background(), first.Hex(), f.branch.Hex(), "manager", "scanned wrong item"); err != nil {
		t.Fatal(err)
	}

	if err := f.ledger.CancelOrder(context.Background(), sold.Order.Id.Hex(), f.branch.Hex(), "owner", "customer left"); err != nil {
		t.Fatal(err)
	}

	var line entities.OrderItem
	if err := f.pos.Collection("order_items").FindOne(context.Background(), bson.M{"_id": first}).Decode(&line); err != nil {
		t.Fatal(err)
	}
	if line.CancelReason != "scanned wrong item" || line.UpdatedBy != "manager" {
		t.Fatalf("earlier cancel overwritten: reason %q by %q", line.CancelReason, line.UpdatedBy)
	}
	var standing entities.OrderItem
	if err := f.pos.Collection("order_items").FindOne(context.Background(), bson.M{"_id": sold.Lines[1].Id}).Decode(&standing); err != nil {
		t.Fatal(err)
	}
	if standing.Status != constant.CANCELLED || standing.CancelReason != "customer left" || standing.UpdatedBy != "owner" {
		t.Fatalf("standing line not cancelled by the Order: %q %q by %q", standing.Status, standing.CancelReason, standing.UpdatedBy)
	}
}

// Only lines that open a Stock count towards a Receive's cost.
func TestImportReceiveCostsOnlyTheLinesItImports(t *testing.T) {
	f := newFixture(t)
	id := f.receive("", f.branch, 10, -2, 0)

	got, err := f.ledger.ImportReceive(context.Background(), id.Hex(), f.branch.Hex(), "admin")

	if err != nil {
		t.Fatal(err)
	}
	if got.TotalCost != 40 {
		t.Fatalf("total cost %v, want 40 (10 × 4; the lines of -2 and 0 import nothing)", got.TotalCost)
	}
}
