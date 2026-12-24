package repositories

import (
	"testing"
	"time"

	"pos/app/domain/constant"
	"pos/app/domain/request"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// A Product's sales history (GET /orders/item-details/products/:id) lists
// its standing Lines in the range, with their Orders. The POS app sends no
// range: the handler then reads from the zero time up to now.
func TestGetOrderItemOrderDetailsByProductIdListsTheProductsLines(t *testing.T) {
	f := newSaleFixture(t)
	order := primitive.NewObjectID()
	f.insert("orders", bson.M{"_id": order, "branchId": f.branchId, "code": "OD_000000000001", "status": constant.CONFIRMED})
	sold := insertDetailLine(f, order, f.product, 10, constant.CONFIRMED)
	insertDetailLine(f, order, primitive.NewObjectID(), 20, constant.CONFIRMED)

	ranges := map[string]request.GetOrderRange{
		"no range sent": {EndDate: request.NewFlexibleTime(time.Now().Add(time.Second))},
		"today": {
			StartDate: request.NewFlexibleTime(time.Now().Add(-time.Hour)),
			EndDate:   request.NewFlexibleTime(time.Now().Add(time.Hour)),
		},
	}
	for name, form := range ranges {
		t.Run(name, func(t *testing.T) {
			lines, err := f.orders.GetOrderItemOrderDetailsByProductId(f.product.Hex(), f.branchId.Hex(), form)
			if err != nil {
				t.Fatal(err)
			}
			if len(lines) != 1 || lines[0].Id != sold || lines[0].Order.Code != "OD_000000000001" {
				t.Fatalf("lines %+v, want only %s on OD_000000000001", lines, sold.Hex())
			}
		})
	}
}
