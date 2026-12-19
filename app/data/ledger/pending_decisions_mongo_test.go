package ledger

import (
	"context"
	"testing"

	"pos/app/data/entities"
	"pos/app/domain/constant"
	"pos/app/domain/request"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestASplitTenderRecordsTheChangeOnTheCashPaymentOnly(t *testing.T) {
	f := newFixture(t)
	f.priced(f.tab, 70)
	f.stock(f.tab, 1, 10)
	sale := f.sale("split", 0, request.SaleLine{Quantity: 1})
	sale.Payments = []request.OrderPayment{{Amount: 50, Type: "PromptPay"}, {Amount: 50, Type: "Cash"}}

	sold, err := f.ledger.Sell(context.Background(), sale)
	if err != nil {
		t.Fatal(err)
	}

	var payments []entities.Payment
	cursor, err := f.pos.Collection("payments").Find(context.Background(), bson.M{"orderId": sold.Order.Id})
	if err != nil || cursor.All(context.Background(), &payments) != nil {
		t.Fatal(err)
	}
	change := map[string]float64{}
	for _, p := range payments {
		change[p.Type] += p.Change
	}
	if change["PromptPay"] != 0 || change["Cash"] != 30 {
		t.Fatalf("want change 30 on the cash payment only, got %v", change)
	}
}

func TestCancellingTheLastLineCancelsTheOrder(t *testing.T) {
	f := newFixture(t)
	f.priced(f.tab, 10)
	shelf := f.stock(f.tab, 1, 10)
	sold, err := f.ledger.Sell(context.Background(), f.sale("s1", 100, request.SaleLine{Quantity: 1}, request.SaleLine{Quantity: 2}))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if err := f.ledger.CancelLine(ctx, sold.Lines[0].Id.Hex(), f.branch.Hex(), "manager", "wrong item"); err != nil {
		t.Fatal(err)
	}
	if f.order(sold).Status != constant.CONFIRMED {
		t.Fatal("an Order with a Line left must stay confirmed")
	}
	if err := f.ledger.CancelLine(ctx, sold.Lines[1].Id.Hex(), f.branch.Hex(), "manager", "customer left"); err != nil {
		t.Fatal(err)
	}

	o := f.order(sold)
	if o.Status != constant.CANCELLED || o.CancelReason != "customer left" || o.Total != 0 {
		t.Fatalf("want the Order cancelled at 0 with the last reason, got %s %q %v", o.Status, o.CancelReason, o.Total)
	}
	if n := f.count("payments", bson.M{"orderId": sold.Order.Id, "status": constant.CANCELLED}); n != 1 {
		t.Fatalf("want the payment cancelled, %d are", n)
	}
	if f.line(sold.Lines[0].Id).CancelReason != "wrong item" {
		t.Fatal("the first Line must keep its own reason")
	}
	if f.quantity(shelf) != 10 {
		t.Fatal("both Lines must have put their stock back")
	}
}

func (f *fixture) order(sold *Sold) entities.Order {
	f.t.Helper()
	var o entities.Order
	if err := f.pos.Collection("orders").FindOne(context.Background(), bson.M{"_id": sold.Order.Id}).Decode(&o); err != nil {
		f.t.Fatal(err)
	}
	return o
}

// A Lot deleted by hand since the sale has nothing to take the goods back
// into; the customer still gets the refund, as a cancel still goes through.
func TestAReturnFromADeletedLotStillRefunds(t *testing.T) {
	f := newFixture(t)
	gone, kept := f.stock(f.tab, 1, 0), f.stock(f.tab, 2, 0)
	order, sold := primitive.NewObjectID(), primitive.NewObjectID()
	f.insert("orders", entities.Order{Id: order, BranchId: f.branch, Status: constant.CONFIRMED})
	f.insert("order_items", entities.OrderItem{Id: sold, OrderId: order, BranchId: f.branch, ProductId: f.product, UnitId: f.tab, Quantity: 3, Price: 30, Status: constant.CONFIRMED,
		Stocks: []entities.OrderItemStock{{StockId: gone.Hex(), Quantity: 1}, {StockId: kept.Hex(), Quantity: 2}}})
	if _, err := f.pos.Collection("product_stocks").DeleteOne(context.Background(), bson.M{"_id": gone}); err != nil {
		t.Fatal(err)
	}

	got, err := f.ledger.Return(context.Background(), request.ProductReturn{OrderId: order.Hex(), BranchId: f.branch.Hex(), CreatedBy: "admin",
		Items: []request.ProductReturnItem{{OrderItemId: sold.Hex(), Quantity: 3, Refund: 30}}})

	if err != nil {
		t.Fatalf("the Return must go through, got %v", err)
	}
	if got.TotalRefund != 30 || f.line(sold).ReturnedQty != 3 {
		t.Fatalf("Return not recorded: %+v", got)
	}
	if f.quantity(kept) != 2 {
		t.Fatalf("the Lot that still exists must get its 2 back, has %d", f.quantity(kept))
	}
}

// Orders saved before statuses existed have none; their Lines can be
// cancelled, so emptying one must cancel it like any other.
func TestCancellingTheLastLineOfAnOrderWithoutAStatusCancelsIt(t *testing.T) {
	f := newFixture(t)
	order, line := primitive.NewObjectID(), primitive.NewObjectID()
	f.insert("orders", bson.M{"_id": order, "branchId": f.branch, "total": 30})
	f.insert("order_items", entities.OrderItem{Id: line, OrderId: order, BranchId: f.branch, ProductId: f.product, UnitId: f.tab, Quantity: 1, Price: 30})
	f.insert("payments", entities.Payment{Id: primitive.NewObjectID(), OrderId: order, BranchId: f.branch, Status: constant.ACTIVE, Amount: 30, Type: "CASH"})

	if err := f.ledger.CancelLine(context.Background(), line.Hex(), f.branch.Hex(), "manager", "old bill"); err != nil {
		t.Fatal(err)
	}

	if f.count("orders", bson.M{"_id": order, "status": constant.CANCELLED}) != 1 || f.count("payments", bson.M{"orderId": order, "status": constant.CANCELLED}) != 1 {
		t.Fatal("want the Order and its payment cancelled together")
	}
}

func TestALineWhoseOrderIsGoneCanStillBeCancelled(t *testing.T) {
	f := newFixture(t)
	shelf := f.stock(f.tab, 1, 0)
	line := primitive.NewObjectID()
	f.insert("order_items", entities.OrderItem{Id: line, OrderId: primitive.NewObjectID(), BranchId: f.branch, ProductId: f.product, UnitId: f.tab, Quantity: 2, Price: 20, Status: constant.CONFIRMED,
		Stocks: []entities.OrderItemStock{{StockId: shelf.Hex(), Quantity: 2}}})

	if err := f.ledger.CancelLine(context.Background(), line.Hex(), f.branch.Hex(), "manager", ""); err != nil {
		t.Fatalf("want the cancel to go through, got %v", err)
	}
	if f.quantity(shelf) != 2 {
		t.Fatal("the Line's stock must come back")
	}
}
